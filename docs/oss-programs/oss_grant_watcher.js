/**
 * Google Apps Script — OSS Grant Email Watcher (Anthropic Claude & OpenAI Codex)
 * Monitors Gmail for replies regarding the `bayan` Open Source applications
 * and sends instant Telegram notifications.
 *
 * Quick Setup (3 minutes):
 * 1. Open https://script.google.com -> New Project -> paste this file.
 * 2. Create a Telegram bot via @BotFather to get TELEGRAM_BOT_TOKEN.
 * 3. Message @userinfobot (or your bot, then check getUpdates) to get TELEGRAM_CHAT_ID.
 * 4. In Apps Script: Project Settings -> Script Properties -> Add:
 *      - TELEGRAM_BOT_TOKEN = <your_bot_token>
 *      - TELEGRAM_CHAT_ID   = <your_chat_id>
 * 5. Select `sendTestAlert` from the top dropdown -> Run (authorize Gmail & external requests).
 * 6. Select `setupTrigger` -> Run (starts automatic checks every 15 minutes, 24/7).
 */

const CONFIG = {
  // Gmail search query (covers Anthropic, Claude, OpenAI, Codex, and project name)
  GMAIL_QUERY:
    '(from:anthropic.com OR from:claude.ai OR from:claude.com OR from:openai.com OR subject:(codex OR claude OR anthropic OR openai OR bayan)) newer_than:7d',

  // Label applied to threads that triggered an alert (for quick reference in Gmail)
  LABEL_NAME: 'OSS-Grant-Notified',

  // High-signal keywords that always pass the filter
  GRANT_KEYWORDS: [
    /open[\s-]?source/i,
    /\bbayan\b/i,
    /\bgrant\b/i,
    /\bapplication\b/i,
    /\bapproved\b/i,
    /\baccepted\b/i,
    /\bredeem\b/i,
    /\bredemption\b/i,
    /claude\s+(ultra|max|code)/i,
    /codex\s+(for\s+open\s+source|security|grant|credits)/i,
    /api\s+credits/i,
    /maintainer/i,
  ],

  // Routine noise patterns to ignore (unless a GRANT_KEYWORD is also present)
  NOISE_PATTERNS: [
    /new\s+sign[\s-]?in/i,
    /login\s+code/i,
    /verification\s+code/i,
    /reset\s+your\s+password/i,
    /chatgpt\s+business/i,
    /gift\s+ideas/i,
    /shopping\s+season/i,
    /busy\s+season/i,
    /unsubscribe/i,
  ],

  // Max stored message IDs in Script Properties to prevent unbounded growth
  MAX_STORED_IDS: 300,
  TIMEZONE: 'Africa/Cairo',
};

/**
 * Main watcher function — runs automatically on the 15-minute trigger.
 */
function checkOssGrantReplies() {
  const props = PropertiesService.getScriptProperties();
  const seenIds = getSeenMessageIds_(props);
  const threads = GmailApp.search(CONFIG.GMAIL_QUERY, 0, 25);

  if (!threads.length) return;

  const label = getOrCreateLabel_(CONFIG.LABEL_NAME);
  let updated = false;

  for (const thread of threads) {
    const messages = thread.getMessages();

    for (const msg of messages) {
      const msgId = msg.getId();
      if (seenIds.has(msgId)) continue;

      const from = msg.getFrom() || '';
      const subject = msg.getSubject() || '(No Subject)';
      const body = msg.getPlainBody() || '';

      if (!isRelevantGrantEmail_(from, subject, body)) {
        // Mark noise as seen so we don't re-evaluate it every 15 minutes
        seenIds.add(msgId);
        updated = true;
        continue;
      }

      const provider = detectProvider_(from, subject, body);
      const dateStr = Utilities.formatDate(
        msg.getDate(),
        CONFIG.TIMEZONE,
        'yyyy-MM-dd HH:mm'
      );
      const snippet = cleanSnippet_(body, 380);
      const gmailUrl = `https://mail.google.com/mail/u/0/#inbox/${thread.getId()}`;

      const text = [
        `<b>🔔 رد جديد: ${escapeHtml_(provider)}</b>`,
        ``,
        `<b>الموضوع:</b> ${escapeHtml_(subject)}`,
        `<b>من:</b> ${escapeHtml_(from)}`,
        `<b>الوقت:</b> ${escapeHtml_(dateStr)}`,
        ``,
        `<b>ملخص الرسالة:</b>`,
        `${escapeHtml_(snippet)}`,
        ``,
        `🔗 <a href="${gmailUrl}">فتح الإيميل في Gmail</a>`,
      ].join('\n');

      sendTelegramMessage_(text);
      thread.addLabel(label);
      seenIds.add(msgId);
      updated = true;
    }
  }

  if (updated) {
    saveSeenMessageIds_(props, seenIds);
  }
}

/**
 * Decides whether an email is likely related to the OSS grant applications.
 */
function isRelevantGrantEmail_(from, subject, body) {
  const combined = `${subject}\n${body.slice(0, 2500)}`;

  // Filter out common marketing/security emails first so verification codes never leak
  const subjectAndHead = `${subject}\n${body.slice(0, 800)}`;
  if (CONFIG.NOISE_PATTERNS.some((re) => re.test(subjectAndHead))) {
    return false;
  }

  // Always notify if any high-signal grant/project keyword appears
  if (CONFIG.GRANT_KEYWORDS.some((re) => re.test(combined))) {
    return true;
  }

  // Direct non-marketing emails from official domains still pass
  const isOfficialDomain = /@(?:[\w.-]+\.)?(anthropic\.com|claude\.ai|claude\.com|openai\.com)\b/i.test(from);
  const isNoReplyMarketing = /noreply@email\.openai\.com/i.test(from);
  return isOfficialDomain && !isNoReplyMarketing;
}

/**
 * Detects whether the email is from Anthropic/Claude or OpenAI/Codex.
 */
function detectProvider_(from, subject, body) {
  const text = `${from} ${subject} ${body.slice(0, 500)}`;
  if (/anthropic|claude/i.test(text)) return 'Anthropic / Claude for Open Source';
  if (/openai|codex|chatgpt/i.test(text)) return 'OpenAI / Codex for Open Source';
  return 'OSS Grant Update (bayan)';
}

/**
 * Sends an HTML-formatted message via Telegram Bot API.
 */
function sendTelegramMessage_(htmlText) {
  const props = PropertiesService.getScriptProperties();
  const token = props.getProperty('TELEGRAM_BOT_TOKEN');
  const chatId = props.getProperty('TELEGRAM_CHAT_ID');

  if (!token || !chatId) {
    throw new Error(
      'Missing TELEGRAM_BOT_TOKEN or TELEGRAM_CHAT_ID in Script Properties.'
    );
  }

  const url = `https://api.telegram.org/bot${token}/sendMessage`;
  const payload = {
    chat_id: chatId,
    text: htmlText,
    parse_mode: 'HTML',
    disable_web_page_preview: true,
  };

  const response = UrlFetchApp.fetch(url, {
    method: 'post',
    contentType: 'application/json',
    payload: JSON.stringify(payload),
    muteHttpExceptions: true,
  });

  const code = response.getResponseCode();
  if (code < 200 || code >= 300) {
    throw new Error(`Telegram API error (${code}): ${response.getContentText()}`);
  }
}

/**
 * Run ONCE to install the 15-minute automatic trigger (replaces any old one).
 */
function setupTrigger() {
  const triggers = ScriptApp.getProjectTriggers();
  for (const t of triggers) {
    if (t.getHandlerFunction() === 'checkOssGrantReplies') {
      ScriptApp.deleteTrigger(t);
    }
  }

  ScriptApp.newTrigger('checkOssGrantReplies')
    .timeBased()
    .everyMinutes(15)
    .create();

  Logger.log('✅ Trigger installed: checkOssGrantReplies will run every 15 minutes.');
}

/**
 * Run ONCE to verify your Telegram Bot Token & Chat ID work.
 */
function sendTestAlert() {
  sendTelegramMessage_(
    '<b>✅ اختبار ناجح — OSS Grant Watcher</b>\nالسكربت شغال وجاهز يبعتلك تنبيه أول ما Anthropic أو OpenAI يردوا على مشروع <b>bayan</b>.'
  );
  Logger.log('✅ Test alert sent to Telegram.');
}

/* ---------------- Internal Helpers ---------------- */

function getOrCreateLabel_(name) {
  return GmailApp.getUserLabelByName(name) || GmailApp.createLabel(name);
}

function getSeenMessageIds_(props) {
  const raw = props.getProperty('SEEN_MESSAGE_IDS');
  if (!raw) return new Set();
  try {
    return new Set(JSON.parse(raw));
  } catch (e) {
    return new Set();
  }
}

function saveSeenMessageIds_(props, seenSet) {
  const arr = Array.from(seenSet).slice(-CONFIG.MAX_STORED_IDS);
  props.setProperty('SEEN_MESSAGE_IDS', JSON.stringify(arr));
}

function cleanSnippet_(body, maxLen) {
  const compact = body.replace(/\s+/g, ' ').trim();
  return compact.length > maxLen ? `${compact.slice(0, maxLen)}…` : compact;
}

function escapeHtml_(str) {
  return String(str)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;');
}