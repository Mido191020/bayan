(() => {
  const state = {
    sessions: [],
    activeId: '',
    currentId: '',
    turns: [],
    autoFollow: true,
    renderMode: localStorage.getItem('bayan.mode') || 'auto',
    fontSize: parseInt(localStorage.getItem('bayan.fontSize') || '16', 10),
    composerDir: localStorage.getItem('bayan.composerDir') || 'auto',
    previewOpen: false,
    eventSource: null,
  };

  const els = {
    versionPill: document.getElementById('version-pill'),
    sessionSelect: document.getElementById('session-select'),
    btnLive: document.getElementById('btn-live'),
    btnRefresh: document.getElementById('btn-refresh'),
    modeSwitcher: document.getElementById('mode-switcher'),
    btnFontDec: document.getElementById('btn-font-dec'),
    btnFontInc: document.getElementById('btn-font-inc'),
    metaWorkspace: document.getElementById('meta-workspace'),
    metaSource: document.getElementById('meta-source'),
    metaTurns: document.getElementById('meta-turns'),
    transcriptScroll: document.getElementById('transcript-scroll'),
    transcriptContainer: document.getElementById('transcript-container'),
    btnJumpBottom: document.getElementById('btn-jump-bottom'),
    composerDock: document.getElementById('composer-dock'),
    promptComposer: document.getElementById('prompt-composer'),
    composerPreview: document.getElementById('composer-preview'),
    promptHistory: document.getElementById('prompt-history'),
    btnComposerDir: document.getElementById('btn-composer-dir'),
    btnWrapCode: document.getElementById('btn-wrap-code'),
    btnPreviewToggle: document.getElementById('btn-preview-toggle'),
    btnComposerClear: document.getElementById('btn-composer-clear'),
    btnComposerCollapse: document.getElementById('btn-composer-collapse'),
    btnCopyPrompt: document.getElementById('btn-copy-prompt'),
    toast: document.getElementById('toast'),
  };

  let toastTimer = null;
  function showToast(msg) {
    els.toast.textContent = msg;
    els.toast.classList.remove('hidden');
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => els.toast.classList.add('hidden'), 2600);
  }

  async function copyText(text, successMsg) {
    try {
      await navigator.clipboard.writeText(text);
      showToast(successMsg);
      return true;
    } catch {
      const ta = document.createElement('textarea');
      ta.value = text;
      ta.style.position = 'fixed';
      ta.style.opacity = '0';
      document.body.appendChild(ta);
      ta.select();
      const ok = document.execCommand('copy');
      document.body.removeChild(ta);
      if (ok) showToast(successMsg);
      return ok;
    }
  }

  function applyFontSize() {
    state.fontSize = Math.max(13, Math.min(24, state.fontSize));
    document.documentElement.style.setProperty('--prose-size', `${state.fontSize}px`);
    localStorage.setItem('bayan.fontSize', String(state.fontSize));
  }

  function applyRenderMode() {
    localStorage.setItem('bayan.mode', state.renderMode);
    els.transcriptContainer.classList.remove('mode-rtl', 'mode-ltr');
    if (state.renderMode === 'rtl') els.transcriptContainer.classList.add('mode-rtl');
    if (state.renderMode === 'ltr') els.transcriptContainer.classList.add('mode-ltr');

    for (const btn of els.modeSwitcher.querySelectorAll('.seg-btn')) {
      btn.classList.toggle('active', btn.dataset.mode === state.renderMode);
    }
    if (state.currentId) {
      renderTurns(false);
    }
  }

  function applyComposerDir() {
    localStorage.setItem('bayan.composerDir', state.composerDir);
    els.promptComposer.setAttribute('dir', state.composerDir);
    const label = state.composerDir === 'auto' ? 'Auto' : state.composerDir.toUpperCase();
    els.btnComposerDir.textContent = `Dir: ${label}`;
  }

  function isNearBottom() {
    const el = els.transcriptScroll;
    return el.scrollHeight - el.scrollTop - el.clientHeight < 130;
  }

  function scrollToBottom() {
    els.transcriptScroll.scrollTop = els.transcriptScroll.scrollHeight;
    els.btnJumpBottom.classList.add('hidden');
  }

  async function fetchHealth() {
    try {
      const res = await fetch('/api/health');
      const data = await res.json();
      if (data.version) els.versionPill.textContent = data.version;
    } catch {
      // Ignore transient startup failure
    }
  }

  async function loadSessions(selectInitial = false) {
    const res = await fetch('/api/sessions');
    const data = await res.json();
    state.sessions = data.sessions || [];
    state.activeId = data.activeId || '';

    renderSessionSelect();

    if (selectInitial) {
      const preferred = data.initialId || state.activeId || (state.sessions[0] && state.sessions[0].id) || '';
      if (preferred) {
        await loadConversation(preferred, true);
        connectSSE(preferred);
      } else {
        els.transcriptContainer.innerHTML = '<div class="empty-state">No AGY conversations found in ~/.gemini/antigravity-cli yet.</div>';
      }
    }
  }

  function renderSessionSelect() {
    const prev = state.currentId;
    els.sessionSelect.innerHTML = '';
    for (const s of state.sessions) {
      const opt = document.createElement('option');
      opt.value = s.id;
      const ws = s.workspaceName || 'global';
      const liveMark = s.id === state.activeId ? '● ' : '';
      opt.textContent = `${liveMark}[${ws}] ${s.preview} (${s.updatedLabel || ''})`;
      els.sessionSelect.appendChild(opt);
    }
    if (prev && state.sessions.some((s) => s.id === prev)) {
      els.sessionSelect.value = prev;
    }
  }

  async function loadConversation(id, forceScroll = false) {
    if (!id) return;
    const wasNearBottom = forceScroll || isNearBottom();
    const res = await fetch(`/api/conversation?id=${encodeURIComponent(id)}`);
    if (!res.ok) return;
    const data = await res.json();
    const conv = data.conversation;
    if (!conv) return;

    state.currentId = conv.id;
    state.turns = conv.turns || [];
    els.sessionSelect.value = conv.id;

    els.metaWorkspace.textContent = conv.workspace || conv.id;
    els.metaSource.textContent = conv.usedFullLog ? 'transcript_full.jsonl (read-only)' : 'transcript.jsonl (read-only)';
    els.metaTurns.textContent = `${state.turns.length} turns`;

    renderTurns(wasNearBottom);
  }

  function renderTurns(shouldScrollBottom) {
    if (!state.turns.length) {
      els.transcriptContainer.innerHTML = '<div class="empty-state">No user or assistant messages in this conversation yet.</div>';
      return;
    }

    const frag = document.createDocumentFragment();
    for (let i = 0; i < state.turns.length; i++) {
      const turn = state.turns[i];
      const card = document.createElement('article');
      card.className = `turn-card role-${turn.role}`;
      card.dataset.turnIdx = String(i);

      const header = document.createElement('div');
      header.className = 'turn-header';

      const badges = document.createElement('div');
      badges.className = 'turn-badges';

      const roleBadge = document.createElement('span');
      roleBadge.className = 'role-badge';
      roleBadge.textContent = turn.role === 'user' ? 'You' : 'AGY';
      badges.appendChild(roleBadge);

      if (turn.model) {
        const mb = document.createElement('span');
        mb.className = 'model-badge';
        mb.textContent = turn.model;
        badges.appendChild(mb);
      }

      const sb = document.createElement('span');
      sb.className = 'step-badge';
      sb.textContent = `#${turn.stepIndex}`;
      badges.appendChild(sb);
      header.appendChild(badges);

      const actions = document.createElement('div');
      actions.className = 'turn-actions';

      if (turn.rawContent) {
        const copyMdBtn = document.createElement('button');
        copyMdBtn.type = 'button';
        copyMdBtn.className = 'copy-action-btn';
        copyMdBtn.textContent = 'Copy MD';
        copyMdBtn.title = 'Copy exact logical Markdown (unreversed)';
        copyMdBtn.dataset.action = 'copy-md';
        actions.appendChild(copyMdBtn);

        const copyTxtBtn = document.createElement('button');
        copyTxtBtn.type = 'button';
        copyTxtBtn.className = 'copy-action-btn';
        copyTxtBtn.textContent = 'Copy Text';
        copyTxtBtn.title = 'Copy rendered plain text';
        copyTxtBtn.dataset.action = 'copy-text';
        actions.appendChild(copyTxtBtn);
      }

      header.appendChild(actions);
      card.appendChild(header);

      if (state.renderMode === 'raw') {
        const pre = document.createElement('pre');
        pre.className = 'raw-pre';
        pre.textContent = turn.rawContent || '';
        card.appendChild(pre);
      } else if (turn.renderedHtml) {
        const body = document.createElement('div');
        body.className = 'md-body';
        body.innerHTML = turn.renderedHtml;
        card.appendChild(body);
      }

      if (turn.thinkingHtml && state.renderMode !== 'raw') {
        const details = document.createElement('details');
        details.className = 'aux-drawer';
        const sum = document.createElement('summary');
        sum.textContent = 'Thinking';
        const inner = document.createElement('div');
        inner.className = 'md-body';
        inner.innerHTML = turn.thinkingHtml;
        details.appendChild(sum);
        details.appendChild(inner);
        card.appendChild(details);
      }

      if ((turn.toolCalls && turn.toolCalls.length) || (turn.toolOutputs && turn.toolOutputs.length)) {
        const details = document.createElement('details');
        details.className = 'aux-drawer';
        const sum = document.createElement('summary');
        const callCount = turn.toolCalls ? turn.toolCalls.length : 0;
        const outCount = turn.toolOutputs ? turn.toolOutputs.length : 0;
        sum.textContent = `Tools (${callCount} calls${outCount ? `, ${outCount} outputs` : ''})`;
        details.appendChild(sum);

        if (callCount) {
          const list = document.createElement('div');
          list.className = 'tool-call-list';
          for (const tc of turn.toolCalls) {
            const item = document.createElement('div');
            item.className = 'tool-call-item';
            const nameEl = document.createElement('span');
            nameEl.className = 'tool-name';
            nameEl.textContent = tc.name;
            item.appendChild(nameEl);
            if (tc.summary) {
              item.appendChild(document.createTextNode(` — ${tc.summary}`));
            }
            list.appendChild(item);
          }
          details.appendChild(list);
        }

        if (outCount) {
          for (const out of turn.toolOutputs) {
            const pre = document.createElement('pre');
            pre.className = 'tool-output-pre';
            pre.textContent = out.content;
            details.appendChild(pre);
          }
        }
        card.appendChild(details);
      }

      frag.appendChild(card);
    }

    els.transcriptContainer.innerHTML = '';
    els.transcriptContainer.appendChild(frag);

    if (shouldScrollBottom) {
      scrollToBottom();
    } else if (!isNearBottom()) {
      els.btnJumpBottom.classList.remove('hidden');
    }
  }

  function connectSSE(watchedId) {
    if (state.eventSource) {
      state.eventSource.close();
      state.eventSource = null;
    }
    const url = `/api/events?id=${encodeURIComponent(watchedId || '')}`;
    const es = new EventSource(url);
    state.eventSource = es;

    es.addEventListener('update', async (ev) => {
      let payload = {};
      try {
        payload = JSON.parse(ev.data || '{}');
      } catch {
        // ignore parse errors
      }
      await loadSessions(false);

      if (state.autoFollow && payload.activeId && payload.activeId !== state.currentId) {
        await loadConversation(payload.activeId, true);
        connectSSE(payload.activeId);
        return;
      }
      if (state.currentId) {
        await loadConversation(state.currentId, false);
      }
    });
  }

  // Composer history management
  function getHistory() {
    try {
      return JSON.parse(localStorage.getItem('bayan.promptHistory') || '[]');
    } catch {
      return [];
    }
  }

  function saveHistory(text) {
    const trimmed = text.trim();
    if (!trimmed) return;
    const list = getHistory().filter((item) => item !== trimmed);
    list.unshift(trimmed);
    localStorage.setItem('bayan.promptHistory', JSON.stringify(list.slice(0, 15)));
    renderHistoryDropdown();
  }

  function renderHistoryDropdown() {
    const list = getHistory();
    els.promptHistory.innerHTML = '<option value="">History…</option>';
    list.forEach((item, idx) => {
      const opt = document.createElement('option');
      opt.value = String(idx);
      opt.textContent = item.length > 42 ? item.slice(0, 42) + '…' : item;
      els.promptHistory.appendChild(opt);
    });
  }

  let previewDebounce = null;
  async function updateComposerPreview() {
    if (!state.previewOpen) return;
    const md = els.promptComposer.value;
    if (!md.trim()) {
      els.composerPreview.innerHTML = '<div style="color:#8b949e;font-size:13px;">Preview will appear here…</div>';
      return;
    }
    const res = await fetch('/api/render', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ markdown: md }),
    });
    const data = await res.json();
    els.composerPreview.innerHTML = data.html || '';
  }

  async function handleCopyPrompt() {
    const text = els.promptComposer.value;
    if (!text.trim()) {
      showToast('Scratchpad is empty');
      return;
    }
    const ok = await copyText(text, 'Copied clean prompt! Switch to Windows Terminal (Alt+Tab) and press Ctrl+V');
    if (ok) saveHistory(text);
  }

  // Event wiring
  els.transcriptContainer.addEventListener('click', (ev) => {
    const target = ev.target;
    if (!(target instanceof HTMLElement)) return;

    if (target.classList.contains('copy-code-btn')) {
      const card = target.closest('.code-card');
      const code = card && card.querySelector('pre code');
      if (code) {
        copyText(code.textContent || '', 'Copied code block!');
      }
      return;
    }

    if (target.classList.contains('file-link-chip')) {
      const path = target.dataset.localPath || target.textContent || '';
      copyText(path, `Copied path: ${path}`);
      return;
    }

    if (target.classList.contains('copy-action-btn')) {
      const card = target.closest('.turn-card');
      if (!card) return;
      const idx = parseInt(card.dataset.turnIdx || '-1', 10);
      const turn = state.turns[idx];
      if (!turn) return;
      if (target.dataset.action === 'copy-md') {
        copyText(turn.rawContent, 'Copied clean logical Markdown!');
      } else if (target.dataset.action === 'copy-text') {
        const body = card.querySelector('.md-body') || card.querySelector('.raw-pre');
        copyText(body ? body.innerText : turn.rawContent, 'Copied plain text!');
      }
    }
  });

  els.sessionSelect.addEventListener('change', async () => {
    const selectedId = els.sessionSelect.value;
    state.autoFollow = selectedId === state.activeId;
    els.btnLive.classList.toggle('active', state.autoFollow);
    await loadConversation(selectedId, true);
    connectSSE(selectedId);
  });

  els.btnLive.addEventListener('click', async () => {
    state.autoFollow = !state.autoFollow;
    els.btnLive.classList.toggle('active', state.autoFollow);
    if (state.autoFollow && state.activeId && state.activeId !== state.currentId) {
      await loadConversation(state.activeId, true);
      connectSSE(state.activeId);
    }
  });

  els.btnRefresh.addEventListener('click', async () => {
    await loadSessions(false);
    if (state.currentId) await loadConversation(state.currentId, false);
    showToast('Refreshed sessions');
  });

  els.modeSwitcher.addEventListener('click', (ev) => {
    const btn = ev.target.closest('.seg-btn');
    if (!btn) return;
    state.renderMode = btn.dataset.mode || 'auto';
    applyRenderMode();
  });

  els.btnFontDec.addEventListener('click', () => {
    state.fontSize -= 1;
    applyFontSize();
  });

  els.btnFontInc.addEventListener('click', () => {
    state.fontSize += 1;
    applyFontSize();
  });

  els.transcriptScroll.addEventListener('scroll', () => {
    if (isNearBottom()) {
      els.btnJumpBottom.classList.add('hidden');
    }
  });

  els.btnJumpBottom.addEventListener('click', scrollToBottom);

  els.btnComposerDir.addEventListener('click', () => {
    const order = ['auto', 'rtl', 'ltr'];
    const next = order[(order.indexOf(state.composerDir) + 1) % order.length];
    state.composerDir = next;
    applyComposerDir();
  });

  els.btnWrapCode.addEventListener('click', () => {
    const ta = els.promptComposer;
    const start = ta.selectionStart;
    const end = ta.selectionEnd;
    const val = ta.value;
    if (start === end) {
      const insert = '``';
      ta.value = val.slice(0, start) + insert + val.slice(end);
      ta.setSelectionRange(start + 1, start + 1);
    } else {
      const selected = val.slice(start, end);
      ta.value = val.slice(0, start) + '`' + selected + '`' + val.slice(end);
      ta.setSelectionRange(start + 1, end + 1);
    }
    ta.focus();
    updateComposerPreview();
  });

  els.btnPreviewToggle.addEventListener('click', () => {
    state.previewOpen = !state.previewOpen;
    els.btnPreviewToggle.classList.toggle('active', state.previewOpen);
    els.composerPreview.classList.toggle('hidden', !state.previewOpen);
    updateComposerPreview();
  });

  els.btnComposerClear.addEventListener('click', () => {
    els.promptComposer.value = '';
    els.promptComposer.focus();
    updateComposerPreview();
  });

  els.btnComposerCollapse.addEventListener('click', () => {
    const collapsed = els.composerDock.classList.toggle('collapsed');
    els.btnComposerCollapse.textContent = collapsed ? '▴' : '▾';
  });

  els.promptHistory.addEventListener('change', () => {
    const idx = parseInt(els.promptHistory.value, 10);
    const list = getHistory();
    if (!Number.isNaN(idx) && list[idx]) {
      els.promptComposer.value = list[idx];
      els.promptHistory.value = '';
      updateComposerPreview();
      els.promptComposer.focus();
    }
  });

  els.promptComposer.addEventListener('input', () => {
    clearTimeout(previewDebounce);
    previewDebounce = setTimeout(updateComposerPreview, 120);
  });

  els.promptComposer.addEventListener('keydown', (ev) => {
    if ((ev.ctrlKey || ev.metaKey) && ev.key === 'Enter') {
      ev.preventDefault();
      handleCopyPrompt();
    }
  });

  els.btnCopyPrompt.addEventListener('click', handleCopyPrompt);

  // Boot
  applyFontSize();
  applyComposerDir();
  renderHistoryDropdown();
  applyRenderMode();
  fetchHealth();
  loadSessions(true);
})();
