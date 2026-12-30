/* tropis (τρόπις) — Embedded single-page review interface (Vanilla JS, zero CDN) */
(function () {
  'use strict';

  var TOKEN_KEY = 'spec_review_token';
  var THEME_KEY = 'tropis_theme';
  var app = document.getElementById('app');
  var tooltipEl = document.getElementById('term-tooltip');
  var toastRegion = document.getElementById('toast-region');

  var state = {
    token: '',
    reviewAuthRequired: false,
    theme: 'auto',
    seq: 0,
    dialogSeq: 0,
    idSeq: 0,
    queue: null, // { kind: 'rule'|'decision'|'inbox', ids: [...] }
    fileDirty: false,
    staticMode: false,
    lastOverview: null,
    routeAbort: null
  };

  function debounce(fn, delay) {
    var timer = null;
    return function () {
      var ctx = this;
      var args = arguments;
      if (timer) window.clearTimeout(timer);
      timer = window.setTimeout(function () {
        timer = null;
        fn.apply(ctx, args);
      }, delay);
    };
  }

  // ---------------------------------------------------------------------------
  // Escaping, clipboard & small helpers
  // ---------------------------------------------------------------------------

  var ESC_MAP = {
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;',
    "'": '&#39;'
  };

  function esc(value) {
    return String(value == null ? '' : value).replace(/[&<>"']/g, function (ch) {
      return ESC_MAP[ch];
    });
  }

  function nextId(prefix) {
    state.idSeq += 1;
    return prefix + '-' + String(state.idSeq);
  }

  function errorMessage(error) {
    if (!error) return 'Unknown error.';
    if (error.message) return String(error.message);
    return String(error);
  }

  function fallbackCopyText(text) {
    var ta = document.createElement('textarea');
    ta.value = text;
    ta.setAttribute('readonly', '');
    ta.style.position = 'fixed';
    ta.style.top = '-9999px';
    ta.style.left = '-9999px';
    ta.style.opacity = '0';
    document.body.appendChild(ta);
    ta.focus();
    ta.select();
    var ok = false;
    try { ok = document.execCommand('copy'); } catch (_) { ok = false; }
    ta.remove();
    return ok;
  }

  function flashCopyButton(btn) {
    if (!btn || !btn.isConnected) return;
    if (btn._copyTimer) window.clearTimeout(btn._copyTimer);
    if (!btn.dataset.origLabel) btn.dataset.origLabel = btn.textContent || '';
    btn.classList.add('is-copied');
    btn.textContent = 'Copied \u2713';
    btn._copyTimer = window.setTimeout(function () {
      btn.classList.remove('is-copied');
      if (btn.dataset.origLabel != null) btn.textContent = btn.dataset.origLabel;
      btn._copyTimer = null;
    }, 1400);
  }

  function copyToClipboard(text, triggerBtn) {
    var value = String(text == null ? '' : text);
    function onCopied() {
      flashCopyButton(triggerBtn);
      showToast('Copied: ' + value, 'success');
    }
    function onFallback() {
      if (fallbackCopyText(value)) onCopied();
      else showToast('Could not copy to clipboard.', 'error');
    }
    if (navigator.clipboard && navigator.clipboard.writeText) {
      return navigator.clipboard.writeText(value).then(onCopied).catch(onFallback);
    }
    onFallback();
    return Promise.resolve();
  }

  function showErrorIn(el, error, prefix) {
    if (!el) return;
    el.textContent = '';
    el.className = 'banner banner-error';
    el.setAttribute('role', 'alert');
    var p = document.createElement('p');
    p.textContent = (prefix ? prefix + ' ' : '') +
      (error && error.code ? '(' + error.code + ') ' : '') + errorMessage(error);
    el.appendChild(p);
    var details = error && Array.isArray(error.details) ? error.details : [];
    if (details.length) {
      var ul = document.createElement('ul');
      ul.className = 'error-list';
      var initialLimit = 30;
      var renderRange = function (start, end) {
        for (var i = start; i < end && i < details.length; i += 1) {
          var li = document.createElement('li');
          li.textContent = String(details[i]);
          ul.appendChild(li);
        }
      };
      renderRange(0, Math.min(details.length, initialLimit));
      el.appendChild(ul);
      if (details.length > initialLimit) {
        var moreBtn = document.createElement('button');
        moreBtn.type = 'button';
        moreBtn.className = 'button button-small button-quiet';
        moreBtn.style.marginTop = '0.45rem';
        moreBtn.textContent = 'Show all ' + String(details.length) + ' details (' + String(details.length - initialLimit) + ' hidden)';
        moreBtn.addEventListener('click', function () {
          renderRange(initialLimit, details.length);
          moreBtn.remove();
        });
        el.appendChild(moreBtn);
      }
    }
  }

  function showSuccessIn(el, message) {
    if (!el) return;
    el.textContent = '';
    el.className = 'banner banner-success';
    el.setAttribute('role', 'status');
    el.textContent = message;
  }

  function clearFeedback(el) {
    if (!el) return;
    el.textContent = '';
    el.className = '';
    el.removeAttribute('role');
  }

  function showToast(message, type) {
    if (!toastRegion) return;
    var node = document.createElement('div');
    var kind = type === 'error' ? 'toast-error' : (type === 'success' ? 'toast-success' : 'toast-info');
    node.className = 'toast ' + kind;
    node.setAttribute('role', type === 'error' ? 'alert' : 'status');
    node.textContent = message;
    toastRegion.appendChild(node);
    window.setTimeout(function () {
      if (node.parentNode) node.parentNode.removeChild(node);
    }, type === 'error' ? 7000 : 4000);
  }

  function withQuery(path, params) {
    var usp = new URLSearchParams();
    Object.keys(params || {}).forEach(function (key) {
      var value = params[key];
      if (value !== undefined && value !== null && value !== '') {
        usp.set(key, String(value));
      }
    });
    var query = usp.toString();
    return query ? path + '?' + query : path;
  }

  function writeHashQuery(basePath, params) {
    var usp = new URLSearchParams();
    Object.keys(params || {}).forEach(function (key) {
      var value = params[key];
      if (value !== undefined && value !== null && value !== '') {
        usp.set(key, String(value));
      }
    });
    var query = usp.toString();
    var newHash = '#' + basePath + (query ? '?' + query : '');
    try {
      window.history.replaceState(null, '', newHash);
    } catch (error) {
      window.location.hash = newHash;
    }
  }

  function hashChipHtml(value, emptyLabel) {
    if (!value) return '<span class="muted">' + esc(emptyLabel || 'Not set') + '</span>';
    return '<button type="button" class="hash-chip" data-copy="' + esc(value) + '" title="Copy hash">' +
      esc(value) + '</button>';
  }

  // ---------------------------------------------------------------------------
  // Theme & Token storage
  // ---------------------------------------------------------------------------

  // @implements(WEB-BRAND-001#92ab09c8)
  function applyTheme(mode) {
    state.theme = mode || 'auto';
    if (state.theme === 'light' || state.theme === 'dark') {
      document.documentElement.setAttribute('data-theme', state.theme);
    } else {
      document.documentElement.removeAttribute('data-theme');
    }
    try {
      if (state.theme === 'auto') window.localStorage.removeItem(THEME_KEY);
      else window.localStorage.setItem(THEME_KEY, state.theme);
    } catch (e) {}
    var btn = document.getElementById('theme-button');
    if (btn) {
      btn.textContent = 'Theme: ' + state.theme;
      btn.setAttribute('aria-label', 'Color theme: ' + state.theme + '. Click to switch.');
    }
  }

  function readStoredTheme() {
    try {
      var v = window.localStorage.getItem(THEME_KEY);
      return (v === 'light' || v === 'dark') ? v : 'auto';
    } catch (e) {
      return 'auto';
    }
  }

  function readStoredToken() {
    try {
      return window.sessionStorage.getItem(TOKEN_KEY) || '';
    } catch (error) {
      return '';
    }
  }

  function updateTokenButton() {
    var button = document.getElementById('token-button');
    if (!button) return;
    if (!state.reviewAuthRequired) {
      button.hidden = true;
      button.classList.add('is-set');
      var noTokLabel = button.querySelector('.token-label');
      if (noTokLabel) noTokLabel.textContent = 'No token';
      else button.textContent = 'Review token: disabled';
      button.setAttribute('aria-label', 'Review token authentication is disabled on loopback.');
      return;
    }
    button.hidden = false;
    var hasToken = !!state.token;
    button.classList.toggle('is-set', hasToken);
    var label = button.querySelector('.token-label');
    if (label) {
      label.textContent = hasToken ? 'Token active' : 'Set token';
    } else {
      button.textContent = hasToken ? 'Review token: set' : 'Review token: not set';
    }
    button.setAttribute('aria-label', hasToken
      ? 'Review token is set for this session. Select to change it.'
      : 'Review token is not set. Select to enter it.');
  }

  function storeToken(value) {
    var token = value ? String(value) : '';
    state.token = token;
    try {
      if (token) window.sessionStorage.setItem(TOKEN_KEY, token);
      else window.sessionStorage.removeItem(TOKEN_KEY);
    } catch (error) {}
    updateTokenButton();
  }

  // ---------------------------------------------------------------------------
  // API client
  // ---------------------------------------------------------------------------

  function ApiError(status, code, message, details) {
    this.name = 'ApiError';
    this.status = status;
    this.code = code;
    this.message = message || code || 'Request failed.';
    this.details = Array.isArray(details) ? details : [];
  }
  ApiError.prototype = Object.create(Error.prototype);
  ApiError.prototype.constructor = ApiError;

  // @implements(WEB-PAGES-001#0bda9385)
  var staticSnapshotPromise = null;

  async function loadStaticSnapshot() {
    if (staticSnapshotPromise) return staticSnapshotPromise;
    staticSnapshotPromise = (async function () {
      var response;
      try {
        response = await fetch('data.json', { cache: 'no-store' });
      } catch (error) {
        throw new ApiError(0, 'NETWORK_ERROR', 'Cannot load the static snapshot data.json.');
      }
      if (!response || !response.ok) {
        throw new ApiError(response ? response.status : 0, 'SNAPSHOT_ERROR', 'Cannot load the static snapshot data.json.');
      }
      try {
        return await response.json();
      } catch (error) {
        throw new ApiError(0, 'INVALID_SNAPSHOT', 'The static snapshot data.json is not valid JSON.');
      }
    })();
    try {
      return await staticSnapshotPromise;
    } catch (error) {
      staticSnapshotPromise = null;
      throw error;
    }
  }

  function staticApiError(status, code, message) {
    return new ApiError(status, code, message);
  }

  async function staticApi(path, options) {
    var opts = options || {};
    var method = opts.method || 'GET';
    if (method !== 'GET') {
      throw staticApiError(405, 'READ_ONLY', 'This static documentation site is read-only. Run tropis serve for review actions.');
    }
    var url = new URL(String(path), 'http://tropis.invalid');
    var pathname = url.pathname;
    var params = url.searchParams;
    var snap = await loadStaticSnapshot();
    if (pathname === '/api/overview') return snap.overview;
    if (pathname === '/api/domains') return Array.isArray(snap.domains) ? snap.domains : [];
    if (pathname.indexOf('/api/domains/') === 0) {
      var dname = decodeURIComponent(pathname.slice('/api/domains/'.length));
      var dom = snap.domain_details ? snap.domain_details[dname] : null;
      if (!dom) throw staticApiError(404, 'DOMAIN_NOT_FOUND', 'domain ' + dname + ' does not exist');
      return dom;
    }
    if (pathname === '/api/rules') return Array.isArray(snap.rules) ? snap.rules : [];
    if (pathname.indexOf('/api/rules/') === 0) {
      var rid = decodeURIComponent(pathname.slice('/api/rules/'.length));
      var rule = snap.rule_details ? snap.rule_details[rid] : null;
      if (!rule) throw staticApiError(404, 'RULE_NOT_FOUND', 'rule ' + rid + ' does not exist');
      return rule;
    }
    if (pathname === '/api/ingresses') return Array.isArray(snap.ingresses) ? snap.ingresses : [];
    if (pathname.indexOf('/api/ingresses/') === 0) {
      var iid = decodeURIComponent(pathname.slice('/api/ingresses/'.length));
      var ing = snap.ingress_details ? snap.ingress_details[iid] : null;
      if (!ing) throw staticApiError(404, 'INGRESS_NOT_FOUND', 'ingress point ' + iid + ' does not exist');
      return ing;
    }
    if (pathname === '/api/inbox') {
      var items = Array.isArray(snap.inbox) ? snap.inbox.slice() : [];
      var statusFilter = params.get('status') || '';
      var assignedFilter = params.get('assigned') || '';
      if (statusFilter) items = items.filter(function (item) { return item.status === statusFilter; });
      if (assignedFilter) items = items.filter(function (item) { return item.assigned_to === assignedFilter; });
      if (params.has('blocking')) {
        var rawBlocking = params.get('blocking');
        if (rawBlocking !== 'true' && rawBlocking !== 'false') {
          throw staticApiError(400, 'INVALID_BLOCKING', 'blocking must be true or false');
        }
        var wantBlocking = rawBlocking === 'true';
        items = items.filter(function (item) { return Boolean(item.blocking) === wantBlocking; });
      }
      return items;
    }
    if (pathname.indexOf('/api/inbox/') === 0) {
      var inbId = decodeURIComponent(pathname.slice('/api/inbox/'.length));
      var inb = (Array.isArray(snap.inbox) ? snap.inbox : []).filter(function (item) { return item.id === inbId; })[0];
      if (!inb) throw staticApiError(404, 'INBOX_NOT_FOUND', 'inbox item ' + inbId + ' does not exist');
      return inb;
    }
    if (pathname === '/api/decisions') return Array.isArray(snap.decisions) ? snap.decisions : [];
    if (pathname.indexOf('/api/decisions/') === 0) {
      var decId = decodeURIComponent(pathname.slice('/api/decisions/'.length));
      var dec = snap.decision_details ? snap.decision_details[decId] : null;
      if (!dec) throw staticApiError(404, 'DECISION_NOT_FOUND', 'decision ' + decId + ' does not exist');
      return dec;
    }
    if (pathname === '/api/comments') {
      var comments = Array.isArray(snap.comments) ? snap.comments.slice() : [];
      var targetFilter = params.get('target') || '';
      var commentStatus = params.get('status') || '';
      if (targetFilter) comments = comments.filter(function (comment) { return comment.target === targetFilter; });
      if (commentStatus) comments = comments.filter(function (comment) { return comment.status === commentStatus; });
      return comments;
    }
    if (pathname === '/api/files') return snap.files || { files: [] };
    if (pathname === '/api/files/content') {
      var filePath = params.get('path') || '';
      if (!filePath) throw staticApiError(400, 'MISSING_PATH', 'path query parameter is required');
      var content = snap.file_contents ? snap.file_contents[filePath] : null;
      if (!content) throw staticApiError(404, 'FILE_NOT_FOUND', 'file ' + filePath + ' does not exist');
      return content;
    }
    if (pathname === '/api/verify') return snap.verify || { ok: true, documents: [] };
    if (pathname === '/api/report') return snap.report || { rules: [], ingresses: [] };
    throw staticApiError(404, 'NOT_FOUND', 'route not found');
  }

  async function api(path, options) {
    if (state.staticMode) {
      return staticApi(path, options);
    }
    var opts = options || {};
    var method = opts.method || 'GET';
    var init = {
      method: method,
      headers: {},
      cache: 'no-store'
    };
    var signal = opts.signal !== undefined
      ? opts.signal
      : (method === 'GET' && !opts.background && state.routeAbort ? state.routeAbort.signal : null);
    if (signal) {
      init.signal = signal;
    }
    if (opts.body !== undefined) {
      init.headers['Content-Type'] = 'application/json';
      init.body = JSON.stringify(opts.body);
    }
    var token = opts.token !== undefined ? opts.token : state.token;
    if (token) {
      init.headers['Authorization'] = 'Bearer ' + token;
    }
    var response;
    try {
      response = await fetch(path, init);
    } catch (error) {
      if (error && error.name === 'AbortError') {
        var abortErr = new ApiError(0, 'ABORTED', 'Request aborted.');
        abortErr.aborted = true;
        throw abortErr;
      }
      throw new ApiError(0, 'NETWORK_ERROR', 'Cannot reach the local server. Check that tropis serve is running.');
    }
    var reviewAuth = response.headers && response.headers.get ? response.headers.get('X-Tropis-Review-Auth') : null;
    if (reviewAuth === 'none' || reviewAuth === 'required') {
      var required = reviewAuth !== 'none';
      if (state.reviewAuthRequired !== required) {
        state.reviewAuthRequired = required;
        updateTokenButton();
      }
    }
    var payload = null;
    try {
      var text = await response.text();
      payload = text ? JSON.parse(text) : null;
    } catch (error) {
      payload = null;
    }
    if (!response.ok) {
      if (response.status === 401) {
        state.reviewAuthRequired = true;
        storeToken('');
        if (opts.token === undefined && !opts._retriedAuth) {
          var promptMsg = method === 'GET'
            ? 'This server requires the terminal review token printed by tropis serve.'
            : 'This write action needs the terminal review token printed by tropis serve.';
          var nextToken = await askToken(promptMsg);
          if (nextToken) {
            var retryOpts = Object.assign({}, opts, { token: nextToken, _retriedAuth: true });
            return api(path, retryOpts);
          }
          var cancelErr = new ApiError(401, 'AUTH_CANCELLED', 'Authentication cancelled.');
          cancelErr.cancelled = true;
          throw cancelErr;
        }
      }
      var body = payload && payload.error ? payload.error : {};
      throw new ApiError(
        response.status,
        body.code || ('HTTP_' + String(response.status)),
        body.message || ('Request failed with status ' + String(response.status)),
        Array.isArray(body.details) ? body.details : []
      );
    }
    return payload;
  }

  // ---------------------------------------------------------------------------
  // Dialogs
  // ---------------------------------------------------------------------------

  function openDialog(title, options) {
    var opts = options || {};
    var previouslyFocused = document.activeElement;
    var backdrop = document.createElement('div');
    backdrop.className = 'modal-backdrop';
    var modal = document.createElement('div');
    modal.className = 'modal' + (opts.modalClass ? ' ' + opts.modalClass : '');
    modal.setAttribute('role', 'dialog');
    modal.setAttribute('aria-modal', 'true');
    var titleId = 'dialog-title-' + String(++state.dialogSeq);
    if (title) {
      modal.setAttribute('aria-labelledby', titleId);
      var heading = document.createElement('h2');
      heading.id = titleId;
      heading.textContent = title;
      modal.appendChild(heading);
    } else if (opts.ariaLabel) {
      modal.setAttribute('aria-label', opts.ariaLabel);
    }

    var body = document.createElement('div');
    body.className = opts.rawBody ? '' : 'modal-body';
    var footer = document.createElement('div');
    footer.className = 'modal-footer';
    modal.appendChild(body);
    if (!opts.noFooter) modal.appendChild(footer);
    backdrop.appendChild(modal);

    var closed = false;

    function focusableItems() {
      var selector = 'button, [href], input, select, textarea, [tabindex]:not([tabindex="-1"])';
      return Array.prototype.slice.call(modal.querySelectorAll(selector)).filter(function (el) {
        return !el.disabled && el.offsetParent !== null;
      });
    }

    function onKeyDown(event) {
      if (event.key === 'Escape') {
        event.preventDefault();
        close();
        return;
      }
      if (event.key !== 'Tab') return;
      var items = focusableItems();
      if (!items.length) { event.preventDefault(); return; }
      var first = items[0];
      var last = items[items.length - 1];
      if (event.shiftKey && document.activeElement === first) {
        event.preventDefault();
        last.focus();
      } else if (!event.shiftKey && document.activeElement === last) {
        event.preventDefault();
        first.focus();
      }
    }

    function close() {
      if (closed) return;
      closed = true;
      document.removeEventListener('keydown', onKeyDown, true);
      if (backdrop.parentNode) backdrop.parentNode.removeChild(backdrop);
      if (previouslyFocused && typeof previouslyFocused.focus === 'function') {
        try { previouslyFocused.focus(); } catch (error) {}
      }
      if (typeof opts.onClose === 'function') opts.onClose();
    }

    backdrop.addEventListener('mousedown', function (event) {
      if (event.target === backdrop) close();
    });
    document.addEventListener('keydown', onKeyDown, true);
    document.body.appendChild(backdrop);

    return { body: body, footer: footer, modal: modal, close: close };
  }

  function askConfirm(options) {
    return new Promise(function (resolve) {
      var settled = false;
      var dialog;
      function finish(value) {
        if (settled) return;
        settled = true;
        dialog.close();
        resolve(value);
      }
      dialog = openDialog(options.title, {
        onClose: function () { if (!settled) { settled = true; resolve(false); } }
      });
      var message = document.createElement('p');
      message.className = 'pre-wrap';
      message.textContent = options.message || '';
      dialog.body.appendChild(message);

      var cancelButton = document.createElement('button');
      cancelButton.type = 'button';
      cancelButton.className = 'button';
      cancelButton.textContent = options.cancelText || 'Cancel';
      cancelButton.addEventListener('click', function () { finish(false); });

      var confirmButton = document.createElement('button');
      confirmButton.type = 'button';
      confirmButton.className = 'button ' + (options.danger ? 'button-danger' : 'button-primary');
      confirmButton.textContent = options.confirmText || 'Confirm';
      confirmButton.addEventListener('click', function () { finish(true); });

      dialog.footer.appendChild(cancelButton);
      dialog.footer.appendChild(confirmButton);
      if (options.danger) cancelButton.focus();
      else confirmButton.focus();
    });
  }

  function askReason(options) {
    return new Promise(function (resolve) {
      var settled = false;
      var dialog;
      function finish(value) {
        if (settled) return;
        settled = true;
        dialog.close();
        resolve(value);
      }
      dialog = openDialog(options.title, {
        onClose: function () { if (!settled) { settled = true; resolve(null); } }
      });
      var message = document.createElement('p');
      message.className = 'pre-wrap';
      message.textContent = options.message || '';
      dialog.body.appendChild(message);

      var field = document.createElement('div');
      field.className = 'field';
      var fieldId = nextId('reason');
      var label = document.createElement('label');
      label.setAttribute('for', fieldId);
      label.textContent = options.label || 'Reason';
      var textarea = document.createElement('textarea');
      textarea.id = fieldId;
      textarea.rows = 4;
      textarea.required = true;
      textarea.placeholder = 'Explain what needs to change...';
      field.appendChild(label);
      field.appendChild(textarea);
      dialog.body.appendChild(field);

      var feedback = document.createElement('div');
      feedback.className = 'form-feedback';
      dialog.body.appendChild(feedback);

      var cancelButton = document.createElement('button');
      cancelButton.type = 'button';
      cancelButton.className = 'button';
      cancelButton.textContent = 'Cancel';
      cancelButton.addEventListener('click', function () { finish(null); });

      var confirmButton = document.createElement('button');
      confirmButton.type = 'button';
      confirmButton.className = 'button ' + (options.danger ? 'button-danger' : 'button-primary');
      confirmButton.textContent = options.confirmText || 'Confirm';
      confirmButton.addEventListener('click', function () {
        var value = textarea.value.trim();
        if (!value) {
          showErrorIn(feedback, { message: 'A reason is required.' });
          textarea.focus();
          return;
        }
        finish(value);
      });

      dialog.footer.appendChild(cancelButton);
      dialog.footer.appendChild(confirmButton);
      textarea.focus();
    });
  }

  function askToken(promptMessage) {
    return new Promise(function (resolve) {
      var settled = false;
      var dialog;
      function finish(value) {
        if (settled) return;
        settled = true;
        dialog.close();
        resolve(value);
      }
      dialog = openDialog('Terminal review token', {
        onClose: function () { if (!settled) { settled = true; resolve(null); } }
      });

      if (promptMessage) {
        var note = document.createElement('div');
        note.className = 'banner banner-info';
        note.textContent = promptMessage;
        dialog.body.appendChild(note);
      }

      var field = document.createElement('div');
      field.className = 'field';
      var inputId = nextId('review-token');
      var label = document.createElement('label');
      label.setAttribute('for', inputId);
      label.textContent = 'Review token';
      var input = document.createElement('input');
      input.id = inputId;
      input.type = 'password';
      input.autocomplete = 'off';
      input.spellcheck = false;
      input.placeholder = 'Paste token from tropis serve output';
      field.appendChild(label);
      field.appendChild(input);
      var hint = document.createElement('span');
      hint.className = 'field-hint';
      hint.textContent = 'Stored in sessionStorage for this tab only.';
      field.appendChild(hint);
      dialog.body.appendChild(field);

      var feedback = document.createElement('div');
      feedback.className = 'form-feedback';
      dialog.body.appendChild(feedback);

      function submit() {
        var value = input.value.trim();
        if (!value) {
          showErrorIn(feedback, { message: 'A review token is required.' });
          input.focus();
          return;
        }
        storeToken(value);
        finish(value);
      }

      if (state.token) {
        var clearBtn = document.createElement('button');
        clearBtn.type = 'button';
        clearBtn.className = 'button button-quiet';
        clearBtn.textContent = 'Clear token';
        clearBtn.style.marginRight = 'auto';
        clearBtn.addEventListener('click', function () {
          storeToken('');
          showToast('Review token cleared from this tab.', 'info');
          finish(null);
        });
        dialog.footer.appendChild(clearBtn);
      }

      var cancelButton = document.createElement('button');
      cancelButton.type = 'button';
      cancelButton.className = 'button';
      cancelButton.textContent = 'Cancel';
      cancelButton.addEventListener('click', function () { finish(null); });

      var saveButton = document.createElement('button');
      saveButton.type = 'button';
      saveButton.className = 'button button-primary';
      saveButton.textContent = 'Save token';
      saveButton.addEventListener('click', submit);

      input.addEventListener('keydown', function (event) {
        if (event.key === 'Enter') { event.preventDefault(); submit(); }
      });

      dialog.footer.appendChild(cancelButton);
      dialog.footer.appendChild(saveButton);
      input.focus();
    });
  }

  async function ensureToken(promptMessage) {
    if (state.token) return state.token;
    return askToken(promptMessage || 'This review action needs the terminal review token printed by tropis serve.');
  }

  async function performReview(requestFn) {
    if (!state.reviewAuthRequired) {
      try {
        var directValue = await requestFn('');
        return { cancelled: false, value: directValue };
      } catch (error) {
        if (!(error instanceof ApiError && error.status === 401)) {
          throw error;
        }
        state.reviewAuthRequired = true;
        updateTokenButton();
      }
    }
    for (var attempt = 0; attempt < 3; attempt += 1) {
      var prompt = attempt > 0
        ? 'The review token was refused. Enter the terminal review token again.'
        : 'This review action needs the terminal review token printed by tropis serve.';
      var token = await ensureToken(prompt);
      if (!token) return { cancelled: true };
      try {
        var value = await requestFn(token);
        return { cancelled: false, value: value };
      } catch (error) {
        if (error instanceof ApiError && error.status === 401) {
          storeToken('');
          showToast('The review token was refused. Enter the token again.', 'error');
          continue;
        }
        throw error;
      }
    }
    throw new ApiError(401, 'TOKEN_REFUSED', 'The review token was refused three times.');
  }

  // ---------------------------------------------------------------------------
  // Global Quick Search / Command Palette (Cmd+K / Ctrl+K)
  // ---------------------------------------------------------------------------

  async function openCommandPalette() {
    var dialog = openDialog('', { modalClass: 'palette-modal', rawBody: true, noFooter: true, ariaLabel: 'Quick search' });
    dialog.body.innerHTML =
      '<div class="palette-input-wrap">' +
        '<svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">' +
          '<circle cx="11" cy="11" r="8"></circle><path d="m21 21-4.3-4.3"></path>' +
        '</svg>' +
        '<input type="search" id="palette-input" class="palette-input" placeholder="Search rules, decisions, inbox, ingress, files..." autocomplete="off">' +
        '<kbd class="kbd">ESC</kbd>' +
      '</div>' +
      '<div id="palette-results" class="palette-results"><p class="empty-state" style="padding:1rem">Loading index...</p></div>' +
      '<div class="palette-footer"><span>↑↓ navigate &middot; Enter open</span><span id="palette-count"></span></div>';

    var input = dialog.body.querySelector('#palette-input');
    var resultsEl = dialog.body.querySelector('#palette-results');
    var countEl = dialog.body.querySelector('#palette-count');
    input.focus();

    var entries = [];
    var filtered = [];
    var activeIdx = 0;

    function renderMatches() {
      var q = input.value.trim().toLowerCase();
      filtered = entries.filter(function (e) {
        if (!q) return true;
        return e.haystack.indexOf(q) !== -1;
      }).slice(0, 40);
      if (activeIdx >= filtered.length) activeIdx = 0;
      if (countEl) countEl.textContent = String(filtered.length) + ' matches';
      if (!filtered.length) {
        resultsEl.innerHTML = '<p class="empty-state" style="padding:1rem">No matching documents or files.</p>';
        return;
      }
      resultsEl.innerHTML = filtered.map(function (item, idx) {
        return '<button type="button" class="palette-item' + (idx === activeIdx ? ' is-active' : '') + '" data-idx="' + idx + '">' +
          '<span class="palette-item-main">' +
            '<span class="badge badge-neutral">' + esc(item.group) + '</span>' +
            '<span class="mono" style="font-weight:650">' + esc(item.id) + '</span>' +
            '<span class="palette-item-title muted">' + esc(item.title) + '</span>' +
          '</span>' +
          (item.badgeHtml || '') +
        '</button>';
      }).join('');
    }

    function openSelected() {
      var item = filtered[activeIdx];
      if (!item) return;
      dialog.close();
      window.location.hash = item.href;
    }

    input.addEventListener('input', debounce(function () { activeIdx = 0; renderMatches(); }, 100));
    input.addEventListener('keydown', function (event) {
      if (event.key === 'ArrowDown') {
        event.preventDefault();
        if (filtered.length) { activeIdx = (activeIdx + 1) % filtered.length; renderMatches(); }
      } else if (event.key === 'ArrowUp') {
        event.preventDefault();
        if (filtered.length) { activeIdx = (activeIdx - 1 + filtered.length) % filtered.length; renderMatches(); }
      } else if (event.key === 'Enter') {
        event.preventDefault();
        openSelected();
      }
    });

    resultsEl.addEventListener('click', function (event) {
      var btn = event.target.closest('.palette-item');
      if (!btn) return;
      activeIdx = Number(btn.getAttribute('data-idx')) || 0;
      openSelected();
    });

    try {
      var res = await Promise.all([
        api('/api/domains').catch(function () { return []; }),
        api('/api/rules').catch(function () { return []; }),
        api('/api/decisions').catch(function () { return []; }),
        api('/api/inbox').catch(function () { return []; }),
        api('/api/ingresses').catch(function () { return []; }),
        api('/api/files').catch(function () { return { files: [] }; })
      ]);
      entries.push({
        group: 'View', id: 'report', title: 'Implementation status report (code & test coverage)', href: '#/report',
        badgeHtml: '<span class="badge badge-ok">report</span>',
        haystack: 'report implementation status coverage tags'
      });
      (res[0] || []).forEach(function (dom) {
        entries.push({
          group: 'Domain', id: dom.domain, title: (dom.prefix ? '[' + dom.prefix + '] ' : '') + (dom.title || ''), href: '#/domains/' + encodeURIComponent(dom.domain),
          badgeHtml: '<span class="chip">' + esc(dom.rules_validated || 0) + '/' + esc(dom.rules_total || 0) + '</span>',
          haystack: ('domain ' + dom.domain + ' ' + (dom.prefix || '') + ' ' + (dom.title || '')).toLowerCase()
        });
      });
      (res[1] || []).forEach(function (r) {
        entries.push({
          group: 'Rule', id: r.id, title: r.title || '', href: '#/rules/' + encodeURIComponent(r.id),
          badgeHtml: ruleStatusBadge(r),
          haystack: (r.id + ' ' + (r.title || '') + ' ' + (r.domain || '') + ' ' + (r.status || '')).toLowerCase()
        });
      });
      (res[2] || []).forEach(function (d) {
        entries.push({
          group: String(d.kind || 'ADR').toUpperCase(), id: d.id, title: d.title || '', href: '#/decisions/' + encodeURIComponent(d.id),
          badgeHtml: decisionStatusBadge(d),
          haystack: (d.id + ' ' + (d.title || '') + ' ' + (d.status || '')).toLowerCase()
        });
      });
      (res[3] || []).forEach(function (i) {
        entries.push({
          group: 'Inbox', id: i.id, title: i.title || '', href: '#/inbox/' + encodeURIComponent(i.id),
          badgeHtml: inboxStatusBadge(i.status),
          haystack: (i.id + ' ' + (i.title || '') + ' ' + (i.kind || '') + ' ' + (i.status || '')).toLowerCase()
        });
      });
      (res[4] || []).forEach(function (g) {
        entries.push({
          group: 'Ingress', id: g.id, title: g.operation || '', href: '#/ingresses/' + encodeURIComponent(g.id),
          badgeHtml: kindBadge(g.kind),
          haystack: (g.id + ' ' + (g.operation || '') + ' ' + (g.domain || '')).toLowerCase()
        });
      });
      ((res[5] && res[5].files) || []).forEach(function (f) {
        entries.push({
          group: 'File', id: baseName(f.path), title: f.path, href: '#/files?path=' + encodeURIComponent(f.path),
          badgeHtml: f.kind ? kindBadge(f.kind) : '',
          haystack: String(f.path || '').toLowerCase()
        });
      });
      renderMatches();
    } catch (error) {
      resultsEl.innerHTML = '<p class="empty-state" style="padding:1rem">Could not load search index.</p>';
    }
  }

  // ---------------------------------------------------------------------------
  // Reusable creation modals (Inbox item & Decision record)
  // ---------------------------------------------------------------------------

  function optionsHtml(values, labels, selected) {
    return values.map(function (value) {
      return '<option value="' + esc(value) + '"' + (String(value) === String(selected) ? ' selected' : '') + '>' +
        esc(labels[value]) + '</option>';
    }).join('');
  }

  function openNewInboxModal(defaultTarget) {
    var dialog = openDialog('Open a new inbox item');
    var kindLabels = {
      question: 'question',
      missing_rule: 'missing_rule',
      contradiction: 'contradiction',
      change_request: 'change_request',
      suspect_link: 'suspect_link'
    };

    dialog.body.innerHTML =
      '<form class="form" id="modal-inbox-form" novalidate>' +
        '<div class="form-grid">' +
          '<div class="field"><label for="m-inbox-kind">Kind</label>' +
            '<select id="m-inbox-kind">' + optionsHtml(Object.keys(kindLabels), kindLabels, 'question') + '</select></div>' +
          '<div class="field"><label for="m-inbox-assigned">Assigned owner</label>' +
            '<select id="m-inbox-assigned">' + optionsHtml(['human', 'agent'], { human: 'human', agent: 'agent' }, 'human') + '</select></div>' +
        '</div>' +
        '<div class="field"><label for="m-inbox-title">Title</label>' +
          '<input type="text" id="m-inbox-title" required maxlength="200" placeholder="Short summary of the question or change"></div>' +
        '<div class="field"><label for="m-inbox-target">Target document identifiers</label>' +
          '<input type="text" id="m-inbox-target" required value="' + esc(defaultTarget || '') + '" placeholder="MDL-ID-001, ADR-0004">' +
          '<span class="field-hint">Separate multiple identifiers with commas or spaces.</span></div>' +
        '<div class="checkbox-field">' +
          '<input type="checkbox" id="m-inbox-blocking" checked>' +
          '<label for="m-inbox-blocking">Blocking item (blocks agent implementation until resolved)</label>' +
        '</div>' +
        '<div class="field"><label for="m-inbox-text">Details</label>' +
          '<textarea id="m-inbox-text" rows="3" placeholder="Describe the question, contradiction or requested change."></textarea></div>' +
        '<div class="form-feedback" id="m-inbox-feedback"></div>' +
      '</form>';

    var cancelBtn = document.createElement('button');
    cancelBtn.type = 'button';
    cancelBtn.className = 'button';
    cancelBtn.textContent = 'Cancel';
    cancelBtn.addEventListener('click', dialog.close);

    var submitBtn = document.createElement('button');
    submitBtn.type = 'button';
    submitBtn.className = 'button button-primary';
    submitBtn.textContent = 'Open item';

    async function handleSubmit() {
      var titleInput = dialog.body.querySelector('#m-inbox-title');
      var targetInput = dialog.body.querySelector('#m-inbox-target');
      var feedback = dialog.body.querySelector('#m-inbox-feedback');
      var title = titleInput.value.trim();
      var targets = targetInput.value.split(/[\s,]+/).map(function (s) { return s.trim(); }).filter(Boolean);
      clearFeedback(feedback);
      if (!title) { showErrorIn(feedback, { message: 'A title is required.' }); titleInput.focus(); return; }
      if (!targets.length) { showErrorIn(feedback, { message: 'At least one target identifier is required.' }); targetInput.focus(); return; }
      submitBtn.disabled = true;
      try {
        var created = await api('/api/inbox', {
          method: 'POST',
          body: {
            kind: dialog.body.querySelector('#m-inbox-kind').value,
            target: targets,
            blocking: dialog.body.querySelector('#m-inbox-blocking').checked,
            assigned_to: dialog.body.querySelector('#m-inbox-assigned').value,
            opened_by: 'human',
            title: title,
            text: dialog.body.querySelector('#m-inbox-text').value
          }
        });
        dialog.close();
        showToast('Inbox item ' + created.id + ' opened.', 'success');
        refreshNavCounts();
        window.location.hash = '#/inbox/' + encodeURIComponent(created.id);
      } catch (error) {
        showErrorIn(feedback, error, 'Could not open inbox item.');
        submitBtn.disabled = false;
      }
    }

    submitBtn.addEventListener('click', handleSubmit);
    dialog.body.querySelector('#modal-inbox-form').addEventListener('submit', function (e) { e.preventDefault(); handleSubmit(); });
    dialog.footer.appendChild(cancelBtn);
    dialog.footer.appendChild(submitBtn);
    dialog.body.querySelector('#m-inbox-title').focus();
  }

  function openNewDecisionModal() {
    var dialog = openDialog('Create a decision record');
    dialog.body.innerHTML =
      '<form class="form" id="modal-decision-form" novalidate>' +
        '<div class="field"><label for="m-dec-kind">Kind</label>' +
          '<select id="m-dec-kind">' + optionsHtml(['adr', 'tdr'], { adr: 'ADR (Architecture Decision Record)', tdr: 'TDR (Technical Design Record)' }, 'adr') + '</select></div>' +
        '<div class="field"><label for="m-dec-title">Title</label>' +
          '<input type="text" id="m-dec-title" required maxlength="200" placeholder="Short imperative decision statement"></div>' +
        '<div class="form-feedback" id="m-dec-feedback"></div>' +
      '</form>';

    var cancelBtn = document.createElement('button');
    cancelBtn.type = 'button';
    cancelBtn.className = 'button';
    cancelBtn.textContent = 'Cancel';
    cancelBtn.addEventListener('click', dialog.close);

    var submitBtn = document.createElement('button');
    submitBtn.type = 'button';
    submitBtn.className = 'button button-primary';
    submitBtn.textContent = 'Create decision';

    async function handleSubmit() {
      var titleInput = dialog.body.querySelector('#m-dec-title');
      var feedback = dialog.body.querySelector('#m-dec-feedback');
      var title = titleInput.value.trim();
      clearFeedback(feedback);
      if (!title) { showErrorIn(feedback, { message: 'A title is required.' }); titleInput.focus(); return; }
      submitBtn.disabled = true;
      try {
        var created = await api('/api/decisions', {
          method: 'POST',
          body: { kind: dialog.body.querySelector('#m-dec-kind').value, title: title }
        });
        dialog.close();
        showToast('Decision ' + created.id + ' created.', 'success');
        refreshNavCounts();
        window.location.hash = '#/decisions/' + encodeURIComponent(created.id);
      } catch (error) {
        showErrorIn(feedback, error, 'Could not create decision record.');
        submitBtn.disabled = false;
      }
    }

    submitBtn.addEventListener('click', handleSubmit);
    dialog.body.querySelector('#modal-decision-form').addEventListener('submit', function (e) { e.preventDefault(); handleSubmit(); });
    dialog.footer.appendChild(cancelBtn);
    dialog.footer.appendChild(submitBtn);
    dialog.body.querySelector('#m-dec-title').focus();
  }

  async function openYamlForDocument(id) {
    try {
      var res = await api('/api/files');
      var files = (res && Array.isArray(res.files)) ? res.files : [];
      var suffix = '/' + id + '.yaml';
      var match = files.find(function (f) {
        return f && f.path && (f.path === id + '.yaml' || f.path.slice(-suffix.length) === suffix);
      });
      if (!match) {
        showToast('YAML file for ' + id + ' not found.', 'error');
        return;
      }
      window.location.hash = '#/files?path=' + encodeURIComponent(match.path);
    } catch (error) {
      showToast('Could not locate YAML file: ' + errorMessage(error), 'error');
    }
  }

  // ---------------------------------------------------------------------------
  // Badges, links & sequential queue helpers
  // ---------------------------------------------------------------------------

  function blockingBadge(isBlocking) {
    return isBlocking
      ? '<span class="badge badge-blocking" title="Targeted by a blocking inbox item">blocking</span>'
      : '';
  }

  function ruleStatusBadge(rule) {
    var status = String(rule && rule.status || '').toLowerCase();
    if (status === 'validated') {
      return rule.fresh
        ? '<span class="badge badge-fresh">validated &middot; fresh</span>'
        : '<span class="badge badge-stale">validated &middot; changed</span>';
    }
    if (status === 'draft') {
      if (rule && rule.validated_hash) {
        return '<span class="badge badge-stale" title="Previously validated rule reopened after edits">draft &middot; reopened</span>';
      }
      return '<span class="badge badge-draft">draft</span>';
    }
    if (status === 'extracted') {
      return '<span class="badge badge-extracted" title="Extracted from existing code; awaiting human review">extracted</span>';
    }
    if (status === 'deprecated') return '<span class="badge badge-deprecated">deprecated</span>';
    return '<span class="badge badge-neutral">' + esc(rule && rule.status || 'unknown') + '</span>';
  }

  function decisionStatusBadge(dec) {
    var status = String(dec && dec.status || '').toLowerCase();
    var map = {
      accepted: 'badge-accepted',
      proposed: 'badge-proposed',
      rejected: 'badge-rejected',
      superseded: 'badge-superseded',
      draft: 'badge-draft'
    };
    return '<span class="badge ' + (map[status] || 'badge-neutral') + '">' + esc(status || 'unknown') + '</span>';
  }

  function freshBadge(fresh) {
    return fresh
      ? '<span class="badge badge-fresh">fresh</span>'
      : '<span class="badge badge-stale">needs review</span>';
  }

  function inboxStatusBadge(status) {
    var value = String(status || '').toLowerCase();
    var map = { open: 'badge-open', answered: 'badge-answered', resolved: 'badge-resolved', wontfix: 'badge-wontfix' };
    return '<span class="badge ' + (map[value] || 'badge-neutral') + '">' + esc(value || 'unknown') + '</span>';
  }

  function commentStatusBadge(status) {
    var value = String(status || '').toLowerCase();
    return '<span class="badge ' + (value === 'resolved' ? 'badge-resolved' : 'badge-open') + '">' +
      esc(value === 'resolved' ? 'resolved' : 'open') + '</span>';
  }

  function verifyStatusBadge(status) {
    var raw = String(status == null ? '' : status);
    var key = raw.toLowerCase();
    var map = {
      ok: 'badge-ok',
      stale: 'badge-stale',
      missing: 'badge-missing',
      unknown: 'badge-unknown-status',
      malformed: 'badge-missing',
      orphan: 'badge-missing',
      deprecated: 'badge-deprecated'
    };
    return '<span class="badge ' + (map[key] || 'badge-neutral') + '">' + esc(raw || 'unknown') + '</span>';
  }

  function kindBadge(kind) {
    return '<span class="badge badge-neutral">' + esc(kind || 'unknown') + '</span>';
  }

  function documentRoute(target) {
    var value = String(target == null ? '' : target);
    if (/^(ADR|TDR)-\d+$/.test(value)) return '#/decisions/' + encodeURIComponent(value);
    if (/^[A-Z]{2,4}-IN-\d{3}$/.test(value)) return '#/ingresses/' + encodeURIComponent(value);
    if (/^[A-Z]{2,4}-[A-Z]{2,}-\d{3}$/.test(value)) return '#/rules/' + encodeURIComponent(value);
    if (/^INB-\d+$/.test(value)) return '#/inbox/' + encodeURIComponent(value);
    return null;
  }

  function documentLink(target) {
    var route = documentRoute(target);
    if (!route) return '<span class="mono">' + esc(target) + '</span>';
    return '<a class="mono" href="' + esc(route) + '">' + esc(target) + '</a>';
  }

  function commentTargetRoute(target) {
    var value = String(target == null ? '' : target);
    if (value.indexOf('file:') === 0) return '#/files?path=' + encodeURIComponent(value.slice(5));
    return documentRoute(value);
  }

  function commentTargetLink(target) {
    var value = String(target == null ? '' : target);
    var route = commentTargetRoute(value);
    if (!route) return '<span class="mono">' + esc(value) + '</span>';
    return '<a class="mono" href="' + esc(route) + '">' + esc(value) + '</a>';
  }

  function fileLocationLink(file, line) {
    if (!file) return '<span class="muted">No location</span>';
    var num = Number(line);
    var hasLine = isFinite(num) && num > 0;
    var label = hasLine ? String(file) + ':' + String(num) : String(file);
    var route = '#/files?path=' + encodeURIComponent(String(file));
    if (hasLine) route += '&line=' + String(num);
    return '<a class="mono location-link" href="' + esc(route) + '">' + esc(label) + '</a>';
  }

  // @implements(WEB-QUEUE-001#a585c029)
  function makeQueue(kind, label, list) {
    var src = Array.isArray(list) ? list : [];
    var ids = [];
    var items = [];
    src.forEach(function (entry) {
      if (!entry) return;
      if (typeof entry === 'string') {
        ids.push(entry);
        items.push({ id: entry, title: '', status: '', fresh: false });
        return;
      }
      if (!entry.id) return;
      ids.push(entry.id);
      items.push({
        id: entry.id,
        title: entry.title || '',
        status: entry.status || '',
        fresh: Boolean(entry.fresh)
      });
    });
    return { kind: kind, label: label || '', ids: ids, items: items };
  }

  function updateQueueItemStatus(kind, doc) {
    if (!doc || !doc.id || !state.queue || state.queue.kind !== kind || !Array.isArray(state.queue.items)) return;
    for (var i = 0; i < state.queue.items.length; i += 1) {
      if (state.queue.items[i].id === doc.id) {
        if (doc.title) state.queue.items[i].title = doc.title;
        if (doc.status) state.queue.items[i].status = doc.status;
        if (doc.fresh !== undefined) state.queue.items[i].fresh = Boolean(doc.fresh);
        break;
      }
    }
  }

  function tocDotClass(kind, item) {
    var status = item && item.status ? String(item.status) : '';
    if (kind === 'rule') {
      if (status === 'validated') return item.fresh ? 'toc-dot--ok' : 'toc-dot--warn';
      if (status === 'extracted') return 'toc-dot--extracted';
      if (status === 'draft') return 'toc-dot--draft';
      return 'toc-dot--muted';
    }
    if (kind === 'decision') {
      if (status === 'accepted') return item.fresh ? 'toc-dot--ok' : 'toc-dot--warn';
      if (status === 'proposed' || status === 'draft') return 'toc-dot--draft';
      return 'toc-dot--muted';
    }
    if (kind === 'inbox') {
      if (status === 'resolved') return 'toc-dot--ok';
      if (status === 'open') return 'toc-dot--warn';
      if (status === 'answered') return 'toc-dot--draft';
      return 'toc-dot--muted';
    }
    return 'toc-dot--muted';
  }

  function queueTocCardHtml(kind, currentId, fallbackLabel, fallbackList) {
    var items = null;
    var label = '';
    var badge = '';
    var q = queueNeighbors(kind, currentId);
    if (q && state.queue) {
      items = Array.isArray(state.queue.items) && state.queue.items.length === state.queue.ids.length
        ? state.queue.items
        : state.queue.ids.map(function (id) { return { id: id, title: '', status: '', fresh: false }; });
      label = state.queue.label || (kind === 'rule' ? 'Rules' : (kind === 'decision' ? 'Decisions' : 'Inbox'));
      badge = String(q.index + 1) + ' / ' + String(q.total);
    } else if (Array.isArray(fallbackList) && fallbackList.length > 0) {
      items = fallbackList.map(function (entry) {
        return {
          id: entry.id,
          title: entry.title || '',
          status: entry.status || '',
          fresh: Boolean(entry.fresh)
        };
      });
      label = fallbackLabel || 'Rules';
      badge = String(items.length);
    }
    if (!items || !items.length) return '';

    var linksHtml = items.map(function (item) {
      var isCurrent = item.id === currentId;
      var href = queueRouteFor(kind, item.id);
      return '<a class="toc-item' + (isCurrent ? ' is-current' : '') + '" href="' + esc(href) + '"' +
        ' data-toc-id="' + esc(item.id) + '"' +
        (isCurrent ? ' aria-current="page"' : '') + '>' +
          '<span class="toc-item-head">' +
            '<span class="toc-dot ' + tocDotClass(kind, item) + '" aria-hidden="true"></span>' +
            '<span class="toc-id">' + esc(item.id) + '</span>' +
          '</span>' +
          (item.title ? '<span class="toc-title">' + esc(item.title) + '</span>' : '') +
        '</a>';
    }).join('');

    return '<section class="rail-card rail-toc" aria-label="Table of contents">' +
      '<div class="rail-toc-header">' +
        '<h3 title="' + esc(label) + '">' + esc(label) + '</h3>' +
        '<span class="badge badge-neutral mono">' + esc(badge) + '</span>' +
      '</div>' +
      '<nav class="rail-toc-list" aria-label="' + esc(label) + '">' + linksHtml + '</nav>' +
    '</section>';
  }

  function scrollCurrentTocItem() {
    var active = app.querySelector('.rail-toc .toc-item.is-current');
    if (active && typeof active.scrollIntoView === 'function') {
      try { active.scrollIntoView({ block: 'nearest' }); } catch (_) {}
    }
  }

  function queueNeighbors(kind, currentId) {
    if (!state.queue || state.queue.kind !== kind || !Array.isArray(state.queue.ids)) return null;
    var idx = state.queue.ids.indexOf(currentId);
    if (idx === -1) return null;
    return {
      index: idx,
      total: state.queue.ids.length,
      prev: idx > 0 ? state.queue.ids[idx - 1] : null,
      next: idx + 1 < state.queue.ids.length ? state.queue.ids[idx + 1] : null
    };
  }

  function queueRouteFor(kind, id) {
    if (kind === 'rule') return '#/rules/' + encodeURIComponent(id);
    if (kind === 'decision') return '#/decisions/' + encodeURIComponent(id);
    if (kind === 'inbox') return '#/inbox/' + encodeURIComponent(id);
    return '#/overview';
  }

  function breadcrumbWithQueueHtml(backHref, backLabel, kind, currentId) {
    var q = queueNeighbors(kind, currentId);
    var qHtml = '';
    if (q) {
      var prevBtn = q.prev
        ? '<a class="button button-small button-quiet" id="queue-prev" href="' + esc(queueRouteFor(kind, q.prev)) + '">&larr; Prev</a>'
        : '<button type="button" class="button button-small button-quiet" disabled>&larr; Prev</button>';
      var nextBtn = q.next
        ? '<a class="button button-small button-quiet" id="queue-next" href="' + esc(queueRouteFor(kind, q.next)) + '">Next &rarr;</a>'
        : '<button type="button" class="button button-small button-quiet" disabled>Next &rarr;</button>';
      qHtml = '<div class="queue-bar" aria-label="Review queue">' +
        prevBtn +
        '<span class="queue-pos">' + esc(q.index + 1) + ' / ' + esc(q.total) + '</span>' +
        nextBtn +
      '</div>';
    }
    return '<nav class="breadcrumb" aria-label="Breadcrumb"><a href="' + esc(backHref) + '">&larr; ' + esc(backLabel) + '</a>' + qHtml + '</nav>';
  }

  function renderErrorPage(error, route) {
    var status = error && error.status ? error.status : 0;
    var heading = status === 404 ? 'Not found' : (status === 0 ? 'Connection error' : 'Could not load view');
    var routeLabel = (route && route.parts && route.parts.length) ? route.parts.join(' / ') : 'overview';
    app.innerHTML =
      '<div class="stack"><div class="card">' +
        '<h1>' + esc(heading) + '</h1>' +
        '<div id="error-page-detail"></div>' +
        '<div class="form-actions" style="margin-top:0.85rem">' +
          '<button type="button" class="button button-primary" id="error-retry">Retry</button>' +
          '<a class="button" href="#/overview">Go to overview</a>' +
        '</div>' +
      '</div></div>';
    showErrorIn(document.getElementById('error-page-detail'), error, 'View "' + routeLabel + '" failed.');
    var retry = document.getElementById('error-retry');
    if (retry) retry.addEventListener('click', function () { reloadView({ preserveScroll: false }); });
  }

  // ---------------------------------------------------------------------------
  // Glossary terms & tooltips (WEB-RULE-001.I2)
  // ---------------------------------------------------------------------------

  function prepareTerms(terms) {
    if (!Array.isArray(terms)) return [];
    return terms.filter(function (t) { return t && t.term; }).map(function (t) {
      return {
        term: String(t.term),
        definition: String(t.definition || ''),
        not: Array.isArray(t.not) ? t.not.map(String) : []
      };
    });
  }

  function termSpan(term, displayText) {
    if (!term) return esc(displayText || '');
    var not = Array.isArray(term.not) ? term.not.join('; ') : '';
    return '<span class="term" tabindex="0" data-term="' + esc(term.term) +
      '" data-definition="' + esc(term.definition || '') +
      '" data-not="' + esc(not) +
      '" aria-describedby="term-tooltip">' + esc(displayText || term.term) + '</span>';
  }

  function formatInlineCode(text, terms) {
    var raw = String(text == null ? '' : text);
    var parts = raw.split(/(`[^`]+`)/g);
    return parts.map(function (part) {
      if (part.length >= 2 && part.charAt(0) === '`' && part.charAt(part.length - 1) === '`') {
        return '<code class="inline-code">' + esc(part.slice(1, -1)) + '</code>';
      }
      return highlightTerms(part, terms);
    }).join('');
  }

  function unitCopyBtnHtml(unitId, verifyKinds, unitHashes) {
    var hash = unitHashes && unitHashes[unitId];
    if (!hash) return '';
    var kind = (Array.isArray(verifyKinds) && verifyKinds.length) ? verifyKinds[0] : 'test';
    var snippet = '// @' + kind + '(' + unitId + '#' + hash + ')';
    return '<button type="button" class="tag-copy-btn" data-copy="' + esc(snippet) + '" title="Copy pinned verification tag">Copy @' + esc(kind) + '</button>';
  }

  function diffStatusBadge(status) {
    if (status === 'added') return '<span class="badge badge-ok">NEW</span>';
    if (status === 'modified') return '<span class="badge badge-stale">MODIFIED</span>';
    if (status === 'removed') return '<span class="badge badge-missing">REMOVED</span>';
    return '';
  }

  function inlineWordDiffHtml(before, after, terms) {
    var b = String(before == null ? '' : before);
    var a = String(after == null ? '' : after);
    if (b === a) return formatInlineCode(a, terms);
    if (!b.trim()) return '<ins class="diff-ins">' + formatInlineCode(a, terms) + '</ins>';
    if (!a.trim()) return '<del class="diff-del">' + esc(b) + '</del>';

    var bToks = b.split(/(\s+)/);
    var aToks = a.split(/(\s+)/);
    var n = bToks.length;
    var m = aToks.length;
    if (n * m > 40000) {
      return '<del class="diff-del">' + esc(b) + '</del> <ins class="diff-ins">' + formatInlineCode(a, terms) + '</ins>';
    }

    var dp = new Array(n + 1);
    for (var i = 0; i <= n; i += 1) {
      dp[i] = new Int32Array(m + 1);
    }
    for (var r = n - 1; r >= 0; r -= 1) {
      for (var c = m - 1; c >= 0; c -= 1) {
        if (bToks[r] === aToks[c]) dp[r][c] = dp[r + 1][c + 1] + 1;
        else dp[r][c] = dp[r + 1][c] >= dp[r][c + 1] ? dp[r + 1][c] : dp[r][c + 1];
      }
    }

    var chunks = [];
    var bi = 0;
    var ai = 0;
    function pushChunk(kind, text) {
      if (!text) return;
      if (chunks.length && chunks[chunks.length - 1].kind === kind) {
        chunks[chunks.length - 1].text += text;
      } else {
        chunks.push({ kind: kind, text: text });
      }
    }
    while (bi < n || ai < m) {
      if (bi < n && ai < m && bToks[bi] === aToks[ai]) {
        pushChunk('eq', aToks[ai]);
        bi += 1;
        ai += 1;
      } else if (bi < n && (ai === m || dp[bi + 1][ai] >= dp[bi][ai + 1])) {
        pushChunk('del', bToks[bi]);
        bi += 1;
      } else {
        pushChunk('ins', aToks[ai]);
        ai += 1;
      }
    }

    return chunks.map(function (ch) {
      if (ch.kind === 'del') return '<del class="diff-del">' + esc(ch.text) + '</del>';
      if (ch.kind === 'ins') return '<ins class="diff-ins">' + formatInlineCode(ch.text, terms) + '</ins>';
      return formatInlineCode(ch.text, terms);
    }).join('');
  }

  function unifiedDiffHtml(raw) {
    var text = String(raw || '').trim();
    if (!text) return '<p class="empty-state">No raw YAML diff available.</p>';
    return '<pre class="yaml-diff">' + text.split('\n').map(function (line) {
      var cls = 'yaml-diff-line';
      if (line.indexOf('@@') === 0) cls += ' yaml-diff-hunk';
      else if (line.charAt(0) === '+') cls += ' yaml-diff-add';
      else if (line.charAt(0) === '-') cls += ' yaml-diff-del';
      return '<span class="' + cls + '">' + esc(line) + '</span>';
    }).join('') + '</pre>';
  }

  function indexUnitDiffs(diff) {
    var byId = {};
    var removedByKind = { invariant: [], scenario: [], error: [] };
    if (!diff || !Array.isArray(diff.units)) return { byId: byId, removedByKind: removedByKind };
    diff.units.forEach(function (u) {
      if (!u || !u.id) return;
      if (u.status === 'removed') {
        if (removedByKind[u.kind]) removedByKind[u.kind].push(u);
      } else {
        byId[u.id] = u;
      }
    });
    return { byId: byId, removedByKind: removedByKind };
  }

  function reviewDiffBannerHtml(diff) {
    if (!diff) return '';
    var summaryParts = [];
    var fields = diff.fields || {};
    Object.keys(fields).sort().forEach(function (name) {
      var st = fields[name] && fields[name].status ? fields[name].status : 'modified';
      summaryParts.push('<span class="chip">' + esc(st) + ' ' + esc(name) + '</span>');
    });
    var unitCounts = { added: 0, modified: 0, removed: 0 };
    (diff.units || []).forEach(function (u) {
      if (unitCounts[u.status] != null) unitCounts[u.status] += 1;
    });
    if (unitCounts.modified > 0) summaryParts.push('<span class="badge badge-stale">' + esc(unitCounts.modified) + ' modified unit' + (unitCounts.modified > 1 ? 's' : '') + '</span>');
    if (unitCounts.added > 0) summaryParts.push('<span class="badge badge-ok">' + esc(unitCounts.added) + ' new unit' + (unitCounts.added > 1 ? 's' : '') + '</span>');
    if (unitCounts.removed > 0) summaryParts.push('<span class="badge badge-missing">' + esc(unitCounts.removed) + ' removed unit' + (unitCounts.removed > 1 ? 's' : '') + '</span>');
    if (diff.added_terms && diff.added_terms.length) summaryParts.push('<span class="badge badge-ok">+' + esc(diff.added_terms.length) + ' term</span>');
    if (diff.removed_terms && diff.removed_terms.length) summaryParts.push('<span class="badge badge-missing">&minus;' + esc(diff.removed_terms.length) + ' term</span>');
    if (diff.added_links && diff.added_links.length) summaryParts.push('<span class="badge badge-ok">+' + esc(diff.added_links.length) + ' link</span>');
    if (diff.removed_links && diff.removed_links.length) summaryParts.push('<span class="badge badge-missing">&minus;' + esc(diff.removed_links.length) + ' link</span>');

    var baseLabel = (diff.base_status === 'validated' || diff.base_status === 'accepted')
      ? 'Compared against last ' + diff.base_status + (diff.base_rev ? ' rev ' + diff.base_rev : '')
      : 'Compared against committed HEAD';
    var metaBits = [baseLabel];
    if (diff.base_commit) metaBits.push('commit ' + diff.base_commit);
    if (diff.base_hash) metaBits.push('#' + diff.base_hash);

    return '<section class="card review-diff-banner" id="review-diff-banner">' +
      '<div class="review-diff-head">' +
        '<div>' +
          '<h2 style="margin:0 0 0.2rem">Changes to review</h2>' +
          '<p class="small muted mono" style="margin:0">' + esc(metaBits.join(' \u00b7 ')) + '</p>' +
        '</div>' +
        '<div class="form-actions">' +
          '<button type="button" class="button button-small button-quiet" id="toggle-changes-only" aria-pressed="false">Show changes only</button>' +
          (diff.unified_diff ? '<button type="button" class="button button-small button-quiet" id="toggle-yaml-diff" aria-expanded="false">YAML diff</button>' : '') +
        '</div>' +
      '</div>' +
      (summaryParts.length ? '<div class="review-diff-chips">' + summaryParts.join(' ') + '</div>' : '') +
      (diff.unified_diff ? '<div id="review-yaml-diff" hidden style="margin-top:0.75rem">' + unifiedDiffHtml(diff.unified_diff) + '</div>' : '') +
    '</section>';
  }

  function bindReviewDiffControls() {
    var changesBtn = document.getElementById('toggle-changes-only');
    var mainCol = app.querySelector('.detail-main');
    if (changesBtn && mainCol) {
      changesBtn.addEventListener('click', function () {
        var active = mainCol.classList.toggle('is-changes-only');
        changesBtn.setAttribute('aria-pressed', String(active));
        changesBtn.classList.toggle('button-brass', active);
        changesBtn.classList.toggle('button-quiet', !active);
        changesBtn.textContent = active ? 'Show all sections' : 'Show changes only';
      });
    }
    var yamlBtn = document.getElementById('toggle-yaml-diff');
    var yamlBox = document.getElementById('review-yaml-diff');
    if (yamlBtn && yamlBox) {
      yamlBtn.addEventListener('click', function () {
        var open = yamlBox.hidden;
        yamlBox.hidden = !open;
        yamlBtn.setAttribute('aria-expanded', String(open));
        yamlBtn.textContent = open ? 'Hide YAML diff' : 'YAML diff';
      });
    }
  }

  function invariantCardHtml(inv, terms, unitHashes, unitDiff, hasDiff) {
    var diffCls = unitDiff ? (' spec-card--diff-' + unitDiff.status) : (hasDiff ? ' diff-unchanged' : '');
    var proseHtml = (unitDiff && unitDiff.status === 'modified')
      ? inlineWordDiffHtml(unitDiff.before_text, unitDiff.after_text, terms)
      : (unitDiff && unitDiff.status === 'removed'
          ? '<del class="diff-del">' + esc(unitDiff.before_text || inv.text || '') + '</del>'
          : formatInlineCode(inv.text || '', terms));
    return '<li class="spec-card spec-card--invariant' + diffCls + '">' +
      '<div class="spec-card-head">' +
        '<span class="spec-card-id mono">' + esc(inv.id) + (unitDiff ? ' ' + diffStatusBadge(unitDiff.status) : '') + '</span>' +
        '<span class="spec-card-actions">' + verifyChipsHtml(inv.verify) + (unitDiff && unitDiff.status === 'removed' ? '' : unitCopyBtnHtml(inv.id, inv.verify, unitHashes)) + '</span>' +
      '</div>' +
      '<p class="spec-card-prose pre-wrap">' + proseHtml + '</p>' +
    '</li>';
  }

  function scenarioCardHtml(sc, terms, unitHashes, unitDiff, hasDiff) {
    var diffCls = unitDiff ? (' spec-card--diff-' + unitDiff.status) : (hasDiff ? ' diff-unchanged' : '');
    var isMod = unitDiff && unitDiff.status === 'modified';
    var isRem = unitDiff && unitDiff.status === 'removed';
    var givenHtml = isMod ? inlineWordDiffHtml(unitDiff.before_given, unitDiff.after_given, terms)
      : (isRem ? '<del class="diff-del">' + esc(unitDiff.before_given || '') + '</del>' : formatInlineCode(sc.given || '', terms));
    var whenHtml = isMod ? inlineWordDiffHtml(unitDiff.before_when, unitDiff.after_when, terms)
      : (isRem ? '<del class="diff-del">' + esc(unitDiff.before_when || '') + '</del>' : formatInlineCode(sc.when || '', terms));
    var thenHtml = isMod ? inlineWordDiffHtml(unitDiff.before_then, unitDiff.after_then, terms)
      : (isRem ? '<del class="diff-del">' + esc(unitDiff.before_then || '') + '</del>' : formatInlineCode(sc.then || '', terms));
    return '<li class="spec-card spec-card--scenario' + diffCls + '">' +
      '<div class="spec-card-head">' +
        '<span class="spec-card-id mono">' + esc(sc.id) + (unitDiff ? ' ' + diffStatusBadge(unitDiff.status) : '') + '</span>' +
        '<span class="spec-card-actions">' + verifyChipsHtml(sc.verify) + (isRem ? '' : unitCopyBtnHtml(sc.id, sc.verify, unitHashes)) + '</span>' +
      '</div>' +
      '<div class="gwt-steps">' +
        '<div class="gwt-step">' +
          '<span class="gwt-pill gwt-pill--given">Given</span>' +
          '<span class="gwt-text pre-wrap">' + givenHtml + '</span>' +
        '</div>' +
        '<div class="gwt-step">' +
          '<span class="gwt-pill gwt-pill--when">When</span>' +
          '<span class="gwt-text pre-wrap">' + whenHtml + '</span>' +
        '</div>' +
        '<div class="gwt-step">' +
          '<span class="gwt-pill gwt-pill--then">Then</span>' +
          '<span class="gwt-text pre-wrap">' + thenHtml + '</span>' +
        '</div>' +
      '</div>' +
    '</li>';
  }

  function errorCardHtml(err, terms, unitHashes, unitDiff, hasDiff) {
    var diffCls = unitDiff ? (' spec-card--diff-' + unitDiff.status) : (hasDiff ? ' diff-unchanged' : '');
    var isMod = unitDiff && unitDiff.status === 'modified';
    var isRem = unitDiff && unitDiff.status === 'removed';
    var whenHtml = isMod ? inlineWordDiffHtml(unitDiff.before_when, unitDiff.after_when, terms)
      : (isRem ? '<del class="diff-del">' + esc(unitDiff.before_when || '') + '</del>' : formatInlineCode(err.when || '', terms));
    var respHtml = isMod ? inlineWordDiffHtml(unitDiff.before_response, unitDiff.after_response, terms)
      : (isRem ? '<del class="diff-del">' + esc(unitDiff.before_response || '') + '</del>' : formatInlineCode(err.response || '', terms));
    return '<li class="spec-card spec-card--error' + diffCls + '">' +
      '<div class="spec-card-head">' +
        '<span class="spec-card-id mono">' + esc(err.id) + (unitDiff ? ' ' + diffStatusBadge(unitDiff.status) : '') + '</span>' +
        '<span class="spec-card-actions">' + verifyChipsHtml(err.verify) + (isRem ? '' : unitCopyBtnHtml(err.id, err.verify, unitHashes)) + '</span>' +
      '</div>' +
      '<div class="gwt-steps">' +
        '<div class="gwt-step">' +
          '<span class="gwt-pill gwt-pill--when">When</span>' +
          '<span class="gwt-text pre-wrap">' + whenHtml + '</span>' +
        '</div>' +
        '<div class="gwt-step">' +
          '<span class="gwt-pill gwt-pill--error">Response</span>' +
          '<span class="gwt-text pre-wrap">' + respHtml + '</span>' +
        '</div>' +
      '</div>' +
    '</li>';
  }

  function highlightTerms(text, terms) {
    var raw = String(text == null ? '' : text);
    var list = prepareTerms(terms);
    if (!list.length) return esc(raw);
    var sorted = list.slice().sort(function (a, b) { return b.term.length - a.term.length; });
    var lookup = {};
    sorted.forEach(function (t) {
      var key = t.term.toLowerCase();
      if (!Object.prototype.hasOwnProperty.call(lookup, key)) lookup[key] = t;
    });
    var pattern = sorted.map(function (t) {
      return t.term.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
    }).join('|');
    var regex;
    try { regex = new RegExp('\\b(' + pattern + ')\\b', 'gi'); } catch (error) { return esc(raw); }
    var out = '';
    var last = 0;
    var match;
    while ((match = regex.exec(raw)) !== null) {
      if (match[0].length === 0) { regex.lastIndex += 1; continue; }
      out += esc(raw.slice(last, match.index));
      var term = lookup[match[0].toLowerCase()];
      out += term ? termSpan(term, match[0]) : esc(match[0]);
      last = match.index + match[0].length;
    }
    out += esc(raw.slice(last));
    return out;
  }

  function termsListHtml(terms) {
    var list = prepareTerms(terms);
    if (!list.length) return '<p class="empty-state">No glossary terms attached to this rule.</p>';
    return '<dl class="def-list">' + list.map(function (term) {
      var exclusion = term.not.length
        ? '<span class="term-exclusion"><strong>Not:</strong> ' + esc(term.not.join(', ')) + '</span>'
        : '';
      return '<div><dt>' + termSpan(term, term.term) + '</dt><dd>' + esc(term.definition) + exclusion + '</dd></div>';
    }).join('') + '</dl>';
  }

  function initTermTooltips() {
    if (!tooltipEl || !app) return;
    function hideTooltip() { tooltipEl.hidden = true; tooltipEl.textContent = ''; }
    function positionTooltip(termEl) {
      var rect = termEl.getBoundingClientRect();
      tooltipEl.style.left = '0px';
      tooltipEl.style.top = '0px';
      var tipRect = tooltipEl.getBoundingClientRect();
      var margin = 8;
      var left = Math.min(window.innerWidth - margin - tipRect.width, Math.max(margin, rect.left));
      var top = rect.bottom + 6;
      if (top + tipRect.height > window.innerHeight - margin) top = rect.top - tipRect.height - 6;
      tooltipEl.style.left = Math.max(margin, Math.round(left)) + 'px';
      tooltipEl.style.top = Math.max(margin, Math.round(top)) + 'px';
    }
    function showTooltip(termEl) {
      var term = termEl.getAttribute('data-term') || termEl.textContent || '';
      var definition = termEl.getAttribute('data-definition') || '';
      var not = termEl.getAttribute('data-not') || '';
      tooltipEl.textContent = '';
      var title = document.createElement('strong');
      title.className = 'tooltip-term';
      title.textContent = term;
      var def = document.createElement('span');
      def.textContent = definition;
      tooltipEl.appendChild(title);
      tooltipEl.appendChild(def);
      if (not) {
        var exclusions = document.createElement('span');
        exclusions.className = 'tooltip-not';
        exclusions.textContent = 'Not: ' + not;
        tooltipEl.appendChild(exclusions);
      }
      tooltipEl.hidden = false;
      positionTooltip(termEl);
    }

    document.addEventListener('mouseover', function (e) {
      var t = e.target && e.target.closest ? e.target.closest('.term') : null;
      if (t) showTooltip(t);
    });
    document.addEventListener('mouseout', function (e) {
      var t = e.target && e.target.closest ? e.target.closest('.term') : null;
      if (t) hideTooltip();
    });
    document.addEventListener('focusin', function (e) {
      var t = e.target && e.target.closest ? e.target.closest('.term') : null;
      if (t) showTooltip(t);
    });
    document.addEventListener('focusout', function (e) {
      var t = e.target && e.target.closest ? e.target.closest('.term') : null;
      if (t) hideTooltip();
    });
    document.addEventListener('keydown', function (e) {
      if (e.key === 'Escape' && !tooltipEl.hidden) hideTooltip();
    });
    window.addEventListener('scroll', function () { if (!tooltipEl.hidden) hideTooltip(); }, true);
    window.addEventListener('resize', function () { if (!tooltipEl.hidden) hideTooltip(); });
  }

  // ---------------------------------------------------------------------------
  // Sidebar live counts & verification helpers
  // ---------------------------------------------------------------------------

  function gapTotal(verification) {
    if (!verification) return 0;
    return (Number(verification.stale) || 0) +
      (Number(verification.missing) || 0) +
      (Number(verification.unknown) || 0) +
      (Number(verification.malformed) || 0) +
      (Number(verification.orphans) || 0) +
      (Number(verification.deprecated) || 0);
  }

  function setNavBadge(id, count, opts) {
    var el = document.getElementById(id);
    if (!el) return;
    var n = Number(count) || 0;
    el.textContent = String(n);
    el.hidden = false;
    el.classList.toggle('has-gaps', !!(opts && opts.danger && n > 0));
    el.classList.toggle('has-attention', !!(opts && opts.attention && !opts.danger && n > 0));
    if (opts && opts.title) el.setAttribute('title', opts.title);
  }

  function updateNavCounts(overview) {
    if (!overview) return;
    state.lastOverview = overview;
    var rules = overview.rules || {};
    var inbox = overview.inbox || {};
    var decisions = overview.decisions || {};
    var comments = overview.comments || {};
    var verification = overview.verification || {};
    setNavBadge('nav-domains-count', overview.domains || 0, {
      title: String(overview.domains || 0) + ' bounded domains'
    });
    setNavBadge('nav-inbox-count', inbox.open || 0, {
      danger: (inbox.blocking || 0) > 0,
      attention: (inbox.open || 0) > 0,
      title: String(inbox.open || 0) + ' open, ' + String(inbox.answered || 0) + ' answered, ' + String(inbox.blocking || 0) + ' blocking'
    });
    var pendingRules = (rules.draft || 0) + (rules.extracted || 0);
    setNavBadge('nav-rules-count', pendingRules, {
      attention: pendingRules > 0,
      title: String(rules.draft || 0) + ' draft, ' + String(rules.extracted || 0) + ' extracted of ' + String(rules.total || 0) + ' rules'
    });
    setNavBadge('nav-decisions-count', decisions.proposed || 0, {
      attention: (decisions.proposed || 0) > 0,
      title: String(decisions.proposed || 0) + ' proposed of ' + String(decisions.total || 0) + ' decisions'
    });
    setNavBadge('nav-comments-count', comments.open || 0, {
      attention: (comments.open || 0) > 0,
      title: String(comments.open || 0) + ' open comments'
    });
    updateGapCount(verification);
  }

  // ---------------------------------------------------------------------------
  // Offline Mermaid 13.0.0 diagram engine (Marine & Brass theme), sanitized
  // with locally bundled DOMPurify 3.5.2 before DOM insertion.
  // @implements(WEB-GRAPH-001#aec201d2)
  // ---------------------------------------------------------------------------

  var mermaidSeq = 0;

  function isDarkModeActive() {
    if (state.theme === 'dark') return true;
    if (state.theme === 'light') return false;
    return !!(window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches);
  }

  function configureMermaid() {
    if (!window.mermaid) return false;
    var dark = isDarkModeActive();
    window.mermaid.initialize({
      startOnLoad: false,
      securityLevel: 'strict',
      secure: ['secure', 'securityLevel', 'startOnLoad', 'maxTextSize', 'maxEdges', 'themeCSS', 'fontFamily'],
      theme: 'base',
      flowchart: { curve: 'basis', padding: 16, nodeSpacing: 40, rankSpacing: 52, htmlLabels: false, useMaxWidth: false },
      sequence: { mirrorActors: false, messageMargin: 34, useMaxWidth: false },
      themeVariables: dark ? {
        background: '#152236',
        primaryColor: '#1a2b44',
        primaryTextColor: '#f1f5f9',
        primaryBorderColor: '#e2b466',
        secondaryColor: '#101a2b',
        secondaryTextColor: '#cbd5e1',
        secondaryBorderColor: '#2e4464',
        tertiaryColor: '#0b1320',
        lineColor: '#93a7be',
        textColor: '#f1f5f9',
        mainBkg: '#1a2b44',
        nodeBorder: '#e2b466',
        clusterBkg: '#101a2b',
        clusterBorder: '#2e4464',
        actorBkg: '#1a2b44',
        actorBorder: '#e2b466',
        actorTextColor: '#f1f5f9',
        signalColor: '#cbd5e1',
        signalTextColor: '#f1f5f9',
        noteBkgColor: '#1e2f47',
        noteTextColor: '#f1f5f9',
        noteBorderColor: '#e2b466',
        fontFamily: 'system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif',
        fontSize: '14px'
      } : {
        background: '#f8fafc',
        primaryColor: '#eef3f9',
        primaryTextColor: '#0b192c',
        primaryBorderColor: '#1e3a5f',
        secondaryColor: '#fdf6e7',
        secondaryTextColor: '#0b192c',
        secondaryBorderColor: '#c8923b',
        tertiaryColor: '#ffffff',
        lineColor: '#526d85',
        textColor: '#0b192c',
        mainBkg: '#eef3f9',
        nodeBorder: '#1e3a5f',
        clusterBkg: '#f3f5f8',
        clusterBorder: '#c2ccd9',
        actorBkg: '#eef3f9',
        actorBorder: '#0b192c',
        actorTextColor: '#0b192c',
        signalColor: '#0b192c',
        signalTextColor: '#0b192c',
        noteBkgColor: '#fef3c7',
        noteTextColor: '#0b192c',
        noteBorderColor: '#c8923b',
        fontFamily: 'system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif',
        fontSize: '14px'
      }
    });
    return true;
  }

  function mId(prefix, raw) {
    return prefix + '_' + String(raw || '').replace(/[^a-zA-Z0-9_]/g, '_');
  }

  function mLabel(text) {
    return String(text == null ? '' : text)
      .replace(/"/g, "'")
      .replace(/\[/g, '(')
      .replace(/\]/g, ')')
      .replace(/\r?\n/g, ' ');
  }

  function downloadTextFile(filename, content, mime) {
    var blob = new Blob([content], { type: mime || 'image/svg+xml;charset=utf-8' });
    var url = URL.createObjectURL(blob);
    var a = document.createElement('a');
    a.href = url;
    a.download = filename;
    document.body.appendChild(a);
    a.click();
    a.remove();
    window.setTimeout(function () { URL.revokeObjectURL(url); }, 1000);
  }

  function mermaidWidgetHtml(id, title, extraControlsHtml) {
    return '<div class="mermaid-widget" data-mermaid-box="' + esc(id) + '">' +
      '<div class="mermaid-card-head">' +
        '<div><h2 style="margin:0">' + esc(title) + '</h2></div>' +
        '<div class="form-actions">' +
          (extraControlsHtml || '') +
          '<button type="button" class="button button-small button-quiet" data-m-toggle="' + esc(id) + '">Source</button>' +
          '<button type="button" class="button button-small button-quiet" data-m-copy="' + esc(id) + '">Copy</button>' +
          '<button type="button" class="button button-small button-quiet" data-m-svg="' + esc(id) + '">SVG</button>' +
          '<button type="button" class="button button-small button-quiet" data-m-expand="' + esc(id) + '" title="Toggle fullscreen (F)">Expand</button>' +
        '</div>' +
      '</div>' +
      '<div class="mermaid-stage-wrap" data-m-stage-wrap="' + esc(id) + '">' +
        '<div class="mermaid-stage" data-m-stage="' + esc(id) + '" tabindex="0" role="region" aria-label="' + esc(title) + '"><p class="muted small">Rendering diagram...</p></div>' +
        '<div class="mermaid-zoom-bar" role="toolbar" aria-label="Diagram zoom controls">' +
          '<button type="button" class="mz-btn" data-m-zoom-out="' + esc(id) + '" title="Zoom out (-)" aria-label="Zoom out">&minus;</button>' +
          '<button type="button" class="mz-btn mz-level" data-m-zoom-level="' + esc(id) + '" title="Reset to 100% (1)">100%</button>' +
          '<button type="button" class="mz-btn" data-m-zoom-in="' + esc(id) + '" title="Zoom in (+)" aria-label="Zoom in">+</button>' +
          '<span class="mz-sep" aria-hidden="true"></span>' +
          '<button type="button" class="mz-btn" data-m-zoom-fit="' + esc(id) + '" title="Fit diagram to viewport (0)">Fit</button>' +
          '<button type="button" class="mz-btn" data-m-zoom-reset="' + esc(id) + '" title="Actual 100% readable size (1)">1:1</button>' +
          '<button type="button" class="mz-btn" data-m-expand-inline="' + esc(id) + '" title="Fullscreen (F)" aria-label="Fullscreen">&#x26F6;</button>' +
        '</div>' +
        '<div class="mermaid-hint" data-m-hint="' + esc(id) + '">Drag to pan &middot; Ctrl/&#8984; + wheel to zoom &middot; Click node to inspect</div>' +
      '</div>' +
      '<pre class="diagram" data-m-source="' + esc(id) + '" hidden></pre>' +
    '</div>';
  }

  var activeMermaidMounts = [];

  function setMermaidFullscreen(widget, enable) {
    if (!widget) return;
    var boxId = widget.getAttribute('data-mermaid-box');
    var next = Boolean(enable);
    widget.classList.toggle('is-fullscreen', next);
    var anyOpen = Boolean(document.querySelector('.mermaid-widget.is-fullscreen'));
    document.body.classList.toggle('has-mermaid-fullscreen', anyOpen);

    var expandBtn = widget.querySelector('[data-m-expand="' + boxId + '"]');
    if (expandBtn) expandBtn.textContent = next ? 'Close (Esc)' : 'Expand';
    var inlineBtn = widget.querySelector('[data-m-expand-inline="' + boxId + '"]');
    if (inlineBtn) {
      inlineBtn.innerHTML = next ? '&#x2715;' : '&#x26F6;';
      inlineBtn.title = next ? 'Exit fullscreen (Esc)' : 'Fullscreen (F)';
    }
    var hint = widget.querySelector('[data-m-hint="' + boxId + '"]');
    if (hint) {
      hint.innerHTML = next
        ? 'Drag to pan &middot; Scroll to zoom &middot; Click node to inspect &middot; Esc close'
        : 'Drag to pan &middot; Ctrl/&#8984; + wheel to zoom &middot; Click node to inspect';
    }
    var stage = widget.querySelector('[data-m-stage="' + boxId + '"]');
    if (stage && stage._mz) {
      window.requestAnimationFrame(function () {
        if (stage._mz) stage._mz.fit();
      });
    }
  }

  function parseSvgNaturalSize(svgEl) {
    var vb = svgEl.getAttribute('viewBox');
    if (vb) {
      var parts = vb.trim().split(/[\s,]+/).map(Number);
      if (parts.length === 4 && parts[2] > 0 && parts[3] > 0) {
        return { w: parts[2], h: parts[3] };
      }
    }
    var wAttr = parseFloat(svgEl.getAttribute('width') || '');
    var hAttr = parseFloat(svgEl.getAttribute('height') || '');
    if (wAttr > 0 && hAttr > 0) return { w: wAttr, h: hAttr };
    try {
      var bb = svgEl.getBBox();
      if (bb && bb.width > 0 && bb.height > 0) return { w: bb.width + 24, h: bb.height + 24 };
    } catch (_) { /* ignore */ }
    var rect = svgEl.getBoundingClientRect();
    return { w: Math.max(320, rect.width || 640), h: Math.max(180, rect.height || 320) };
  }

  function attachMermaidPanZoom(widget, stage, svgEl) {
    var boxId = widget ? widget.getAttribute('data-mermaid-box') : '';
    var canvas = stage.querySelector('.mermaid-canvas');
    if (!canvas || !svgEl) return;

    var dims = parseSvgNaturalSize(svgEl);
    var vw = dims.w;
    var vh = dims.h;

    svgEl.removeAttribute('width');
    svgEl.removeAttribute('height');
    svgEl.style.width = vw + 'px';
    svgEl.style.height = vh + 'px';
    svgEl.style.maxWidth = 'none';
    svgEl.style.display = 'block';

    // Give the inline viewport a comfortable height proportional to the diagram
    var naturalH = Math.min(540, Math.max(250, Math.ceil(vh + 84)));
    stage.style.height = naturalH + 'px';

    var minScale = 0.15;
    var maxScale = 4.5;
    var pz = { scale: 1, tx: 0, ty: 0 };

    function updateReadout() {
      if (!widget) return;
      var lbl = widget.querySelector('[data-m-zoom-level="' + boxId + '"]');
      if (lbl) lbl.textContent = Math.round(pz.scale * 100) + '%';
    }

    function apply() {
      pz.scale = Math.max(minScale, Math.min(maxScale, pz.scale));
      canvas.style.transform = 'translate(' + pz.tx.toFixed(1) + 'px, ' + pz.ty.toFixed(1) + 'px) scale(' + pz.scale.toFixed(4) + ')';
      updateReadout();
    }

    function fit() {
      var rect = stage.getBoundingClientRect();
      var sw = rect.width || 640;
      var sh = rect.height || naturalH;
      var pad = 34;
      var availW = Math.max(120, sw - pad * 2);
      var availH = Math.max(120, sh - pad * 2);
      var nextScale = Math.min(availW / vw, availH / vh, 1.12);
      pz.scale = Math.max(minScale, Math.min(maxScale, nextScale));
      pz.tx = (sw - vw * pz.scale) / 2;
      pz.ty = (sh - vh * pz.scale) / 2;
      apply();
    }

    function reset100() {
      var rect = stage.getBoundingClientRect();
      var sw = rect.width || 640;
      var sh = rect.height || naturalH;
      pz.scale = 1;
      pz.tx = vw <= sw ? (sw - vw) / 2 : 28;
      pz.ty = vh <= sh ? (sh - vh) / 2 : 28;
      apply();
    }

    function zoomAt(nextScale, clientX, clientY) {
      var rect = stage.getBoundingClientRect();
      var px = typeof clientX === 'number' ? (clientX - rect.left) : (rect.width / 2);
      var py = typeof clientY === 'number' ? (clientY - rect.top) : (rect.height / 2);
      var clamped = Math.max(minScale, Math.min(maxScale, nextScale));
      var ratio = clamped / pz.scale;
      pz.tx = px - (px - pz.tx) * ratio;
      pz.ty = py - (py - pz.ty) * ratio;
      pz.scale = clamped;
      apply();
    }

    function zoomBy(factor, clientX, clientY) {
      zoomAt(pz.scale * factor, clientX, clientY);
    }

    stage._mz = {
      fit: fit,
      reset100: reset100,
      zoomBy: zoomBy,
      zoomAt: zoomAt,
      state: pz
    };

    if (!stage.dataset.mzBound) {
      stage.dataset.mzBound = '1';
      var dragging = false;
      var capturedPointerId = null;
      var startX = 0;
      var startY = 0;
      var startTx = 0;
      var startTy = 0;
      var moved = 0;
      var activePointers = {};
      var pinchDist = 0;
      var pinchScale = 1;

      function pointerCount() { return Object.keys(activePointers).length; }
      function pinchMetrics() {
        var ids = Object.keys(activePointers);
        var a = activePointers[ids[0]];
        var b = activePointers[ids[1]];
        return {
          dist: Math.hypot(b.x - a.x, b.y - a.y),
          cx: (a.x + b.x) / 2,
          cy: (a.y + b.y) / 2
        };
      }

      stage.addEventListener('pointerdown', function (e) {
        if (e.button !== 0 && e.pointerType === 'mouse') return;
        if (!stage._mz) return;
        activePointers[e.pointerId] = { x: e.clientX, y: e.clientY };
        if (pointerCount() === 2) {
          dragging = false;
          var m = pinchMetrics();
          pinchDist = m.dist || 1;
          pinchScale = stage._mz.state.scale;
          return;
        }
        dragging = true;
        capturedPointerId = null;
        moved = 0;
        startX = e.clientX;
        startY = e.clientY;
        startTx = stage._mz.state.tx;
        startTy = stage._mz.state.ty;
      });

      stage.addEventListener('pointermove', function (e) {
        if (!stage._mz) return;
        if (activePointers[e.pointerId]) {
          activePointers[e.pointerId] = { x: e.clientX, y: e.clientY };
        }
        if (pointerCount() === 2) {
          var m = pinchMetrics();
          if (pinchDist > 0) {
            stage._mz.zoomAt(pinchScale * (m.dist / pinchDist), m.cx, m.cy);
          }
          return;
        }
        if (!dragging) return;
        var dx = e.clientX - startX;
        var dy = e.clientY - startY;
        moved = Math.max(moved, Math.hypot(dx, dy));
        if (moved > 3) {
          if (capturedPointerId === null) {
            capturedPointerId = e.pointerId;
            stage.classList.add('is-dragging');
            if (stage.setPointerCapture) {
              try { stage.setPointerCapture(e.pointerId); } catch (_) { /* ignore */ }
            }
          }
          stage._mz.state.tx = startTx + dx;
          stage._mz.state.ty = startTy + dy;
          var c = stage.querySelector('.mermaid-canvas');
          if (c) {
            c.style.transform = 'translate(' + stage._mz.state.tx.toFixed(1) + 'px, ' + stage._mz.state.ty.toFixed(1) + 'px) scale(' + stage._mz.state.scale.toFixed(4) + ')';
          }
        }
      });

      function endPointer(e) {
        delete activePointers[e.pointerId];
        if (capturedPointerId === e.pointerId && stage.releasePointerCapture) {
          try { stage.releasePointerCapture(e.pointerId); } catch (_) { /* ignore */ }
        }
        if (dragging && moved > 5) {
          stage._mzSuppressClickUntil = Date.now() + 220;
        }
        if (pointerCount() < 2) pinchDist = 0;
        dragging = false;
        capturedPointerId = null;
        stage.classList.remove('is-dragging');
      }

      stage.addEventListener('pointerup', endPointer);
      stage.addEventListener('pointercancel', endPointer);

      stage.addEventListener('wheel', function (e) {
        if (!stage._mz) return;
        var isFs = widget && widget.classList.contains('is-fullscreen');
        if (!e.ctrlKey && !e.metaKey && !isFs) return;
        e.preventDefault();
        var factor = Math.exp(-e.deltaY * 0.0022);
        factor = Math.max(0.74, Math.min(1.36, factor));
        stage._mz.zoomBy(factor, e.clientX, e.clientY);
      }, { passive: false });

      stage.addEventListener('dblclick', function (e) {
        if (!stage._mz) return;
        if (e.target && e.target.closest && e.target.closest('[data-nav-node]')) return;
        e.preventDefault();
        if (e.shiftKey) stage._mz.fit();
        else stage._mz.zoomBy(1.35, e.clientX, e.clientY);
      });

      stage.addEventListener('keydown', function (e) {
        if (!stage._mz) return;
        if (e.key === '+' || e.key === '=') { e.preventDefault(); stage._mz.zoomBy(1.25); }
        else if (e.key === '-' || e.key === '_') { e.preventDefault(); stage._mz.zoomBy(0.8); }
        else if (e.key === '0') { e.preventDefault(); stage._mz.fit(); }
        else if (e.key === '1') { e.preventDefault(); stage._mz.reset100(); }
        else if (e.key === 'f' || e.key === 'F') {
          e.preventDefault();
          if (widget) setMermaidFullscreen(widget, !widget.classList.contains('is-fullscreen'));
        }
      });
    }

    window.requestAnimationFrame(function () {
      if (stage.isConnected && stage._mz) stage._mz.fit();
    });
  }

  // ---------------------------------------------------------------------------
  // Graph Inspector Drawer (inspect nodes without leaving the diagram)
  // ---------------------------------------------------------------------------

  var drawerState = {
    el: null,
    history: [],
    currentRoute: null,
    seq: 0,
    selectedNodeEl: null
  };

  function parseInspectorRoute(route) {
    var clean = String(route || '').replace(/^#/, '');
    var m;
    if ((m = clean.match(/^\/rules\/([^/?#]+)/))) {
      return { kind: 'rule', id: decodeURIComponent(m[1]), route: '#' + clean };
    }
    if ((m = clean.match(/^\/domains\/([^/?#]+)/))) {
      return { kind: 'domain', id: decodeURIComponent(m[1]), route: '#' + clean };
    }
    if ((m = clean.match(/^\/ingresses\/([^/?#]+)/))) {
      return { kind: 'ingress', id: decodeURIComponent(m[1]), route: '#' + clean };
    }
    if ((m = clean.match(/^\/decisions\/([^/?#]+)/))) {
      return { kind: 'decision', id: decodeURIComponent(m[1]), route: '#' + clean };
    }
    if ((m = clean.match(/^\/inbox\/([^/?#]+)/))) {
      return { kind: 'inbox', id: decodeURIComponent(m[1]), route: '#' + clean };
    }
    return null;
  }

  function drawerLinkHtml(target, label) {
    var route = documentRoute(target);
    if (!route) return '<span class="mono">' + esc(label || target) + '</span>';
    return '<button type="button" class="drawer-inline-link mono" data-drawer-route="' + esc(route) + '">' + esc(label || target) + '</button>';
  }

  function clearSelectedGraphNode() {
    if (drawerState.selectedNodeEl) {
      drawerState.selectedNodeEl.removeAttribute('data-nav-selected');
      drawerState.selectedNodeEl = null;
    }
  }

  function closeGraphDrawer() {
    clearSelectedGraphNode();
    drawerState.currentRoute = null;
    drawerState.history = [];
    if (drawerState.el) {
      drawerState.el.classList.remove('is-open');
      drawerState.el.setAttribute('aria-hidden', 'true');
    }
  }

  function ensureGraphDrawer() {
    if (drawerState.el && drawerState.el.isConnected) return drawerState.el;
    var el = document.createElement('aside');
    el.id = 'graph-drawer';
    el.className = 'graph-drawer';
    el.setAttribute('role', 'dialog');
    el.setAttribute('aria-label', 'Graph node inspector');
    el.setAttribute('aria-hidden', 'true');
    el.innerHTML =
      '<div class="graph-drawer-head">' +
        '<div class="graph-drawer-title-wrap">' +
          '<button type="button" class="button button-small button-quiet" id="gd-back" hidden title="Back">&larr;</button>' +
          '<span class="chip" id="gd-kind"></span>' +
          '<strong class="mono" id="gd-id"></strong>' +
        '</div>' +
        '<div class="form-actions">' +
          '<button type="button" class="button button-small button-primary" id="gd-open">Open page &#8599;</button>' +
          '<button type="button" class="button button-small button-quiet" id="gd-close" aria-label="Close inspector" title="Close (Esc)">&#x2715;</button>' +
        '</div>' +
      '</div>' +
      '<div class="graph-drawer-body" id="gd-body"></div>';
    document.body.appendChild(el);

    el.querySelector('#gd-close').addEventListener('click', closeGraphDrawer);
    el.querySelector('#gd-back').addEventListener('click', function () {
      if (drawerState.history.length > 1) {
        drawerState.history.pop();
        var prev = drawerState.history[drawerState.history.length - 1];
        openGraphDrawer(prev, { pushHistory: false });
      }
    });
    el.querySelector('#gd-open').addEventListener('click', function () {
      var fsWidget = document.querySelector('.mermaid-widget.is-fullscreen');
      if (fsWidget) setMermaidFullscreen(fsWidget, false);
      var route = drawerState.currentRoute;
      closeGraphDrawer();
      if (route) window.location.hash = route;
    });
    el.addEventListener('click', function (ev) {
      var drBtn = ev.target && ev.target.closest ? ev.target.closest('[data-drawer-route]') : null;
      if (drBtn) {
        ev.preventDefault();
        openGraphDrawer(drBtn.getAttribute('data-drawer-route'), { pushHistory: true });
        return;
      }
      var anchor = ev.target && ev.target.closest ? ev.target.closest('a[href^="#/"]') : null;
      if (anchor && anchor.id !== 'gd-open') {
        var fsWidget = document.querySelector('.mermaid-widget.is-fullscreen');
        if (fsWidget) setMermaidFullscreen(fsWidget, false);
        closeGraphDrawer();
      }
    });

    drawerState.el = el;
    return el;
  }

  function renderDrawerVerification(vdoc) {
    if (!vdoc) return '';
    var rows = Array.isArray(vdoc.rows) ? vdoc.rows : [];
    var rowsHtml = rows.length
      ? '<ul class="gd-list">' + rows.map(function (row) {
          var locs = (row.locations || []).map(function (l) { return fileLocationLink(l.file, l.line); }).join(', ');
          return '<li>' +
            '<div style="display:flex; align-items:center; gap:0.4rem; flex-wrap:wrap;">' +
              verifyStatusBadge(row.status) +
              '<span class="chip">@' + esc(row.kind || '') + '</span>' +
              (row.unit ? '<span class="mono small">' + esc(row.unit) + '</span>' : '') +
            '</div>' +
            (locs ? '<div class="small" style="margin-top:0.2rem">' + locs + '</div>' : '') +
          '</li>';
        }).join('') + '</ul>'
      : '<p class="small muted" style="margin:0">No verification rows.</p>';
    return '<div class="gd-section">' +
      '<div class="gd-section-head"><h3>Verification</h3>' + verifyStatusBadge(vdoc.status) + '</div>' +
      rowsHtml +
    '</div>';
  }

  function renderDrawerRule(rule) {
    var terms = prepareTerms(rule.terms);
    var rdiff = rule.review_diff || null;
    var udiff = indexUnitDiffs(rdiff);
    var stmtDiff = rdiff && rdiff.fields && rdiff.fields.statement ? rdiff.fields.statement : null;
    var implSnippet = '// @implements(' + rule.id + '#' + (rule.semantic_hash || '') + ')';
    var blockingHtml = (rule.blocking && rule.blocking.length)
      ? '<div class="banner banner-warning" style="margin:0">Blocking inbox: ' +
          rule.blocking.map(function (b) { return drawerLinkHtml(b.id, b.id + ' — ' + b.title); }).join(', ') +
        '</div>'
      : '';
    var invHtml = (rule.invariants && rule.invariants.length)
      ? '<div class="gd-section"><h3>Invariants (' + esc(rule.invariants.length) + ')</h3><ul class="spec-card-list">' +
          rule.invariants.map(function (inv) { return invariantCardHtml(inv, terms, rule.unit_hashes, udiff.byId[inv.id], false); }).join('') +
        '</ul></div>'
      : '';
    var scenHtml = (rule.scenarios && rule.scenarios.length)
      ? '<div class="gd-section"><h3>Scenarios (' + esc(rule.scenarios.length) + ')</h3><ul class="spec-card-list">' +
          rule.scenarios.map(function (sc) { return scenarioCardHtml(sc, terms, rule.unit_hashes, udiff.byId[sc.id], false); }).join('') +
        '</ul></div>'
      : '';
    var errHtml = (rule.errors && rule.errors.length)
      ? '<div class="gd-section"><h3>Errors (' + esc(rule.errors.length) + ')</h3><ul class="spec-card-list">' +
          rule.errors.map(function (er) { return errorCardHtml(er, terms, rule.unit_hashes, udiff.byId[er.id], false); }).join('') +
        '</ul></div>'
      : '';
    var linksHtml = (rule.links && rule.links.length)
      ? '<div class="gd-section"><h3>Links</h3><div class="gd-chips">' +
          rule.links.map(function (l) {
            return '<span class="gd-link-pill"><span class="muted small">' + esc(l.type) + '</span> ' + drawerLinkHtml(l.target) + '</span>';
          }).join('') + '</div></div>'
      : '';

    return '<div class="stack">' +
      '<div class="gd-meta-row">' +
        '<button type="button" class="drawer-inline-link chip" data-drawer-route="#/domains/' + esc(encodeURIComponent(rule.domain)) + '">' + esc(rule.domain) + '</button>' +
        ruleStatusBadge(rule) +
        '<span class="chip">rev ' + esc(rule.rev) + '</span>' +
        hashChipHtml(rule.semantic_hash) +
        '<button type="button" class="tag-copy-btn" data-copy="' + esc(implSnippet) + '">Copy @implements</button>' +
      '</div>' +
      '<h2 class="gd-heading">' + esc(rule.title || rule.id) + '</h2>' +
      blockingHtml +
      '<div class="gd-section"><h3>Statement' + (stmtDiff ? ' ' + diffStatusBadge(stmtDiff.status) : '') + '</h3><p class="gd-prose">' + (stmtDiff ? inlineWordDiffHtml(stmtDiff.before, stmtDiff.after, terms) : formatInlineCode(rule.statement || '', terms)) + '</p></div>' +
      renderDrawerVerification(rule.verification) +
      invHtml + scenHtml + errHtml + linksHtml +
      ((rule.comments && rule.comments.length) ? '<div class="gd-section"><h3>Comments</h3><p class="small muted">' + esc(rule.comments.length) + ' comment(s) — open full page to reply.</p></div>' : '') +
    '</div>';
  }

  function renderDrawerDomain(dom) {
    var rules = Array.isArray(dom.rules) ? dom.rules : [];
    var ingresses = Array.isArray(dom.ingresses) ? dom.ingresses : [];
    var deps = Array.isArray(dom.depends_on) ? dom.depends_on : [];
    var usedBy = Array.isArray(dom.depended_by) ? dom.depended_by : [];
    var glossary = Array.isArray(dom.glossary) ? dom.glossary : [];
    var validated = rules.filter(function (r) { return String(r.status || '').toLowerCase() === 'validated'; }).length;

    return '<div class="stack">' +
      '<div class="gd-meta-row">' +
        (dom.prefix ? '<span class="domain-prefix">' + esc(dom.prefix) + '</span>' : '') +
        '<span class="chip">' + esc(validated) + '/' + esc(rules.length) + ' validated</span>' +
        '<span class="chip">' + esc(ingresses.length) + ' ingress</span>' +
        '<span class="chip">' + esc(glossary.length) + ' terms</span>' +
      '</div>' +
      '<h2 class="gd-heading">' + esc(dom.title || dom.domain) + '</h2>' +
      (dom.description ? '<p class="gd-prose">' + esc(dom.description) + '</p>' : '') +
      ((deps.length || usedBy.length) ? '<div class="gd-section"><h3>Dependencies</h3><div class="gd-chips">' +
        deps.map(function (d) { return '<button type="button" class="drawer-inline-link chip" data-drawer-route="#/domains/' + esc(encodeURIComponent(d)) + '">&rarr; ' + esc(d) + '</button>'; }).join('') +
        usedBy.map(function (d) { return '<button type="button" class="drawer-inline-link chip" data-drawer-route="#/domains/' + esc(encodeURIComponent(d)) + '">&larr; ' + esc(d) + '</button>'; }).join('') +
      '</div></div>' : '') +
      '<div class="gd-section"><h3>Rules (' + esc(rules.length) + ')</h3>' +
        (rules.length
          ? '<ul class="gd-list">' + rules.map(function (r) {
              return '<li><div style="display:flex; align-items:center; justify-content:space-between; gap:0.5rem;">' +
                '<button type="button" class="drawer-inline-link mono" data-drawer-route="#/rules/' + esc(encodeURIComponent(r.id)) + '">' + esc(r.id) + '</button>' +
                ruleStatusBadge(r) +
              '</div><div class="small muted">' + esc(r.title || '') + '</div></li>';
            }).join('') + '</ul>'
          : '<p class="small muted">No rules in this domain.</p>') +
      '</div>' +
      (ingresses.length ? '<div class="gd-section"><h3>Ingresses (' + esc(ingresses.length) + ')</h3><ul class="gd-list">' +
        ingresses.map(function (ing) {
          return '<li><button type="button" class="drawer-inline-link mono" data-drawer-route="#/ingresses/' + esc(encodeURIComponent(ing.id)) + '">' + esc(ing.id) + '</button>' +
            ' <span class="mono small muted">' + esc(ing.operation || '') + '</span></li>';
        }).join('') + '</ul></div>' : '') +
    '</div>';
  }

  function renderDrawerIngress(ing) {
    var implSnippet = '// @implements(' + ing.id + '#' + (ing.semantic_hash || '') + ')';
    return '<div class="stack">' +
      '<div class="gd-meta-row">' +
        '<button type="button" class="drawer-inline-link chip" data-drawer-route="#/domains/' + esc(encodeURIComponent(ing.domain)) + '">' + esc(ing.domain) + '</button>' +
        kindBadge(ing.kind) +
        hashChipHtml(ing.semantic_hash) +
        '<button type="button" class="tag-copy-btn" data-copy="' + esc(implSnippet) + '">Copy @implements</button>' +
      '</div>' +
      '<h2 class="gd-heading mono">' + esc(ing.operation || ing.id) + '</h2>' +
      '<div class="gd-section"><h3>Actor</h3><p class="gd-prose">' + esc(ing.actor || '—') + '</p></div>' +
      ((ing.authorization && ing.authorization.length) ? '<div class="gd-section"><h3>Authorization</h3><ul class="gd-list">' +
        ing.authorization.map(function (a) { return '<li class="small">' + esc(a) + '</li>'; }).join('') + '</ul></div>' : '') +
      '<div class="gd-section"><h3>Enforced rules</h3>' +
        ((ing.rules && ing.rules.length)
          ? '<div class="gd-chips">' + ing.rules.map(function (rid) { return drawerLinkHtml(rid); }).join('') + '</div>'
          : '<p class="small muted">None.</p>') +
      '</div>' +
      ((ing.errors && ing.errors.length) ? '<div class="gd-section"><h3>Errors</h3><ul class="gd-list">' +
        ing.errors.map(function (er) { return '<li class="small">' + esc(er) + '</li>'; }).join('') + '</ul></div>' : '') +
      renderDrawerVerification(ing.verification) +
    '</div>';
  }

  function renderDrawerDecision(dec) {
    return '<div class="stack">' +
      '<div class="gd-meta-row">' +
        kindBadge(dec.kind) +
        decisionStatusBadge(dec) +
        freshBadge(dec.fresh) +
        '<span class="chip">rev ' + esc(dec.rev) + '</span>' +
      '</div>' +
      '<h2 class="gd-heading">' + esc(dec.title || dec.id) + '</h2>' +
      '<div class="gd-section"><h3>Context</h3><p class="gd-prose">' + esc(dec.context || '') + '</p></div>' +
      '<div class="gd-section"><h3>Decision</h3><p class="gd-prose">' + esc(dec.decision || '') + '</p></div>' +
      '<div class="gd-section"><h3>Consequences</h3><p class="gd-prose">' + esc(dec.consequences || '') + '</p></div>' +
      ((dec.links && dec.links.length) ? '<div class="gd-section"><h3>Links</h3><div class="gd-chips">' +
        dec.links.map(function (l) { return '<span class="gd-link-pill"><span class="muted small">' + esc(l.type) + '</span> ' + drawerLinkHtml(l.target) + '</span>'; }).join('') +
      '</div></div>' : '') +
    '</div>';
  }

  function renderDrawerInbox(item) {
    return '<div class="stack">' +
      '<div class="gd-meta-row">' +
        kindBadge(item.kind) +
        inboxStatusBadge(item.status) +
        (item.blocking ? '<span class="badge badge-blocking">blocking</span>' : '') +
      '</div>' +
      '<h2 class="gd-heading">' + esc(item.title || item.id) + '</h2>' +
      ((item.target && item.target.length) ? '<div class="gd-section"><h3>Targets</h3><div class="gd-chips">' +
        item.target.map(function (t) { return drawerLinkHtml(t); }).join('') + '</div></div>' : '') +
      ((item.thread && item.thread.length) ? '<div class="gd-section"><h3>Thread</h3><ul class="gd-list">' +
        item.thread.map(function (e) {
          return '<li><strong class="small">' + esc(e.by) + '</strong> <span class="muted small">' + esc(e.at || '') + '</span><div class="small">' + esc(e.text) + '</div></li>';
        }).join('') + '</ul></div>' : '') +
    '</div>';
  }

  async function openGraphDrawer(route, options) {
    var opts = options || {};
    var parsed = parseInspectorRoute(route);
    if (!parsed) {
      window.location.hash = route;
      return;
    }

    var el = ensureGraphDrawer();
    if (opts.nodeEl) {
      clearSelectedGraphNode();
      drawerState.selectedNodeEl = opts.nodeEl;
      opts.nodeEl.setAttribute('data-nav-selected', 'true');
    }

    if (opts.pushHistory !== false) {
      if (!drawerState.history.length || drawerState.history[drawerState.history.length - 1] !== parsed.route) {
        drawerState.history.push(parsed.route);
      }
    }
    drawerState.currentRoute = parsed.route;

    var seq = ++drawerState.seq;
    var kindLabels = { rule: 'Rule', domain: 'Domain', ingress: 'Ingress', decision: 'Decision', inbox: 'Inbox' };
    el.querySelector('#gd-kind').textContent = kindLabels[parsed.kind] || parsed.kind;
    el.querySelector('#gd-id').textContent = parsed.id;
    el.querySelector('#gd-back').hidden = drawerState.history.length <= 1;
    var body = el.querySelector('#gd-body');
    body.innerHTML = '<p class="loading" role="status">Loading ' + esc(parsed.id) + '...</p>';
    body.scrollTop = 0;
    el.classList.add('is-open');
    el.setAttribute('aria-hidden', 'false');

    var apiMap = {
      rule: '/api/rules/' + encodeURIComponent(parsed.id),
      domain: '/api/domains/' + encodeURIComponent(parsed.id),
      ingress: '/api/ingresses/' + encodeURIComponent(parsed.id),
      decision: '/api/decisions/' + encodeURIComponent(parsed.id),
      inbox: '/api/inbox/' + encodeURIComponent(parsed.id)
    };

    try {
      var data = await api(apiMap[parsed.kind]);
      if (seq !== drawerState.seq) return;
      if (parsed.kind === 'rule') body.innerHTML = renderDrawerRule(data);
      else if (parsed.kind === 'domain') body.innerHTML = renderDrawerDomain(data);
      else if (parsed.kind === 'ingress') body.innerHTML = renderDrawerIngress(data);
      else if (parsed.kind === 'decision') body.innerHTML = renderDrawerDecision(data);
      else if (parsed.kind === 'inbox') body.innerHTML = renderDrawerInbox(data);
    } catch (error) {
      if (seq !== drawerState.seq) return;
      body.innerHTML = '<div class="banner banner-error">' + esc(errorMessage(error)) + '</div>';
    }
  }

  function sanitizeMermaidCode(code) {
    return String(code || '').replace(/%%\{[\s\S]*?\}%%/g, '');
  }

  var mermaidSvgSanitizeConfig = {
    USE_PROFILES: { svg: true, svgFilters: true },
    FORBID_TAGS: ['style', 'foreignObject', 'script', 'iframe', 'object', 'embed', 'link', 'meta', 'base', 'form'],
    ALLOW_DATA_ATTR: true
  };

  function sanitizeMermaidSvg(svg) {
    var markup = String(svg || '');
    if (!markup) return '';
    if (!window.DOMPurify || typeof window.DOMPurify.sanitize !== 'function') {
      throw new Error('Mermaid output sanitizer is unavailable');
    }
    return window.DOMPurify.sanitize(markup, mermaidSvgSanitizeConfig);
  }
  window.tropisSanitizeMermaidSvg = sanitizeMermaidSvg;

  async function renderMermaidBox(boxId, code, options) {
    var opts = options || {};
    var safeCode = sanitizeMermaidCode(code);
    var widget = app.querySelector('[data-mermaid-box="' + boxId + '"]');
    var stage = app.querySelector('[data-m-stage="' + boxId + '"]');
    var sourceEl = app.querySelector('[data-m-source="' + boxId + '"]');
    if (!stage) return;
    if (sourceEl) sourceEl.textContent = safeCode;

    // Remember for theme re-render
    activeMermaidMounts = activeMermaidMounts.filter(function (m) { return m.boxId !== boxId; });
    activeMermaidMounts.push({ boxId: boxId, code: safeCode, opts: opts });

    if (!configureMermaid()) {
      stage.innerHTML = '<pre class="diagram" style="width:100%">' + esc(safeCode) + '</pre>';
      return;
    }

    var renderId = 'tropis_m_' + String(++mermaidSeq);
    try {
      var res = await window.mermaid.render(renderId, safeCode);
      if (!stage.isConnected) return;
      var safeSvg = sanitizeMermaidSvg(res.svg);
      if (!safeSvg) throw new Error('Mermaid diagram produced no safe SVG output');
      stage.innerHTML = '<div class="mermaid-canvas">' + safeSvg + '</div>';
      var svgEl = stage.querySelector('svg');
      if (svgEl) {
        attachMermaidPanZoom(widget, stage, svgEl);
        if (opts.nodeRoutes) {
          var allGroups = svgEl.querySelectorAll('g[id]');
          Array.prototype.forEach.call(allGroups, function (g) {
            var gid = g.getAttribute('id') || '';
            var route = Object.prototype.hasOwnProperty.call(opts.nodeRoutes, gid) ? opts.nodeRoutes[gid] : null;
            if (!route) {
              var fm = gid.match(/flowchart-(.+)-\d+$/);
              if (fm && Object.prototype.hasOwnProperty.call(opts.nodeRoutes, fm[1])) {
                route = opts.nodeRoutes[fm[1]];
              }
            }
            if (!route) return;
            g.setAttribute('data-nav-node', 'true');
            g.setAttribute('role', 'link');
            g.setAttribute('tabindex', '0');
            g.addEventListener('click', function (ev) {
              if (stage._mzSuppressClickUntil && Date.now() < stage._mzSuppressClickUntil) return;
              if (ev.metaKey || ev.ctrlKey) {
                if (widget && widget.classList.contains('is-fullscreen')) {
                  setMermaidFullscreen(widget, false);
                }
                closeGraphDrawer();
                window.location.hash = route;
                return;
              }
              openGraphDrawer(route, { nodeEl: g, pushHistory: true });
            });
            g.addEventListener('keydown', function (ev) {
              if (ev.key === 'Enter' || ev.key === ' ') {
                ev.preventDefault();
                openGraphDrawer(route, { nodeEl: g, pushHistory: true });
              }
            });
          });
        }
      }
    } catch (error) {
      if (!stage.isConnected) return;
      stage.innerHTML = '<div style="width:100%; padding:1rem;"><div class="banner banner-warning" style="margin-bottom:0.6rem">Could not render Mermaid diagram: ' +
        esc(errorMessage(error)) + '</div><pre class="diagram">' + esc(code) + '</pre></div>';
    }

    // Bind toolbar controls once
    var toggleBtn = app.querySelector('[data-m-toggle="' + boxId + '"]');
    if (toggleBtn && !toggleBtn.dataset.bound) {
      toggleBtn.dataset.bound = '1';
      toggleBtn.addEventListener('click', function () {
        var src = app.querySelector('[data-m-source="' + boxId + '"]');
        var wrap = app.querySelector('[data-m-stage-wrap="' + boxId + '"]');
        if (!src || !wrap) return;
        var showingSource = !src.hidden;
        src.hidden = showingSource;
        wrap.hidden = !showingSource;
        toggleBtn.textContent = showingSource ? 'Source' : 'Diagram';
      });
    }
    var copyBtn = app.querySelector('[data-m-copy="' + boxId + '"]');
    if (copyBtn && !copyBtn.dataset.bound) {
      copyBtn.dataset.bound = '1';
      copyBtn.addEventListener('click', function () {
        var src = app.querySelector('[data-m-source="' + boxId + '"]');
        if (src) copyToClipboard(src.textContent || '', copyBtn);
      });
    }
    var svgBtn = app.querySelector('[data-m-svg="' + boxId + '"]');
    if (svgBtn && !svgBtn.dataset.bound) {
      svgBtn.dataset.bound = '1';
      svgBtn.addEventListener('click', function () {
        var stg = app.querySelector('[data-m-stage="' + boxId + '"]');
        var svg = stg ? stg.querySelector('svg') : null;
        if (!svg) { showToast('No rendered SVG available.', 'error'); return; }
        downloadTextFile('tropis-' + boxId + '.svg', svg.outerHTML, 'image/svg+xml;charset=utf-8');
        showToast('Downloaded tropis-' + boxId + '.svg', 'success');
      });
    }

    function bindExpand(selector) {
      var btn = app.querySelector(selector);
      if (btn && !btn.dataset.bound) {
        btn.dataset.bound = '1';
        btn.addEventListener('click', function () {
          var w = app.querySelector('[data-mermaid-box="' + boxId + '"]');
          if (w) setMermaidFullscreen(w, !w.classList.contains('is-fullscreen'));
        });
      }
    }
    bindExpand('[data-m-expand="' + boxId + '"]');
    bindExpand('[data-m-expand-inline="' + boxId + '"]');

    function bindZoom(selector, fn) {
      var btn = app.querySelector(selector);
      if (btn && !btn.dataset.bound) {
        btn.dataset.bound = '1';
        btn.addEventListener('click', function () {
          var stg = app.querySelector('[data-m-stage="' + boxId + '"]');
          if (stg && stg._mz) fn(stg._mz);
        });
      }
    }
    bindZoom('[data-m-zoom-in="' + boxId + '"]', function (mz) { mz.zoomBy(1.25); });
    bindZoom('[data-m-zoom-out="' + boxId + '"]', function (mz) { mz.zoomBy(0.8); });
    bindZoom('[data-m-zoom-fit="' + boxId + '"]', function (mz) { mz.fit(); });
    bindZoom('[data-m-zoom-reset="' + boxId + '"]', function (mz) { mz.reset100(); });
    bindZoom('[data-m-zoom-level="' + boxId + '"]', function (mz) { mz.reset100(); });
  }

  function rerenderActiveMermaid() {
    var snapshot = activeMermaidMounts.slice();
    snapshot.forEach(function (m) {
      if (app.querySelector('[data-m-stage="' + m.boxId + '"]')) {
        renderMermaidBox(m.boxId, m.code, m.opts);
      }
    });
  }

  function buildDomainsMermaid(domains, direction, healthByDomain) {
    var dir = direction === 'TD' ? 'TD' : 'LR';
    var dark = isDarkModeActive();
    var lines = ['flowchart ' + dir];
    var nodeRoutes = {};

    if (dark) {
      lines.push('  classDef ok fill:#113224,stroke:#34d399,color:#ecfdf5,stroke-width:2px');
      lines.push('  classDef warn fill:#2f2410,stroke:#e2b466,color:#fef3c7,stroke-width:2px');
      lines.push('  classDef bad fill:#3b161b,stroke:#f87171,color:#fee2e2,stroke-width:2px');
      lines.push('  classDef neutral fill:#162438,stroke:#7cb0e8,color:#f1f5f9,stroke-width:1.5px');
    } else {
      lines.push('  classDef ok fill:#dcfce7,stroke:#15803d,color:#0b192c,stroke-width:2px');
      lines.push('  classDef warn fill:#fef3c7,stroke:#c8923b,color:#0b192c,stroke-width:2px');
      lines.push('  classDef bad fill:#fee2e2,stroke:#b91c1c,color:#0b192c,stroke-width:2px');
      lines.push('  classDef neutral fill:#eef3f9,stroke:#1e3a5f,color:#0b192c,stroke-width:1.5px');
    }

    (domains || []).forEach(function (d) {
      var nid = mId('dom', d.domain);
      nodeRoutes[nid] = '#/domains/' + encodeURIComponent(d.domain);
      var sub;
      var cls = 'neutral';
      if (healthByDomain && healthByDomain[d.domain]) {
        var h = healthByDomain[d.domain];
        sub = h.implOk + '/' + h.rules + ' impl · ' + h.unitsOk + '/' + h.units + ' units';
        if (h.outdated > 0) sub += ' · ' + h.outdated + ' outdated';
        if (h.unpinned > 0) sub += ' · ' + h.unpinned + ' unpinned';
        if (h.outdated > 0) cls = 'bad';
        else if (h.unpinned > 0) cls = 'warn';
        else if (h.rules > 0 && h.implOk === h.rules && h.unitsOk === h.units) cls = 'ok';
        else if (h.implOk > 0 || h.unitsOk > 0) cls = 'warn';
        else cls = 'bad';
      } else {
        sub = (d.rules_validated || 0) + '/' + (d.rules_total || 0) + ' validated · ' + (d.ingress_count || 0) + ' ingress';
        if ((d.rules_total || 0) > 0 && (d.rules_validated || 0) === (d.rules_total || 0)) cls = 'ok';
        else if ((d.rules_draft || 0) > 0 || (d.rules_extracted || 0) > 0) cls = 'warn';
      }
      var title = (d.prefix ? d.prefix + ' · ' : '') + d.domain;
      lines.push('  ' + nid + '["' + mLabel(title) + '\\n' + mLabel(sub) + '"]:::' + cls);
    });

    (domains || []).forEach(function (d) {
      var fromId = mId('dom', d.domain);
      (d.depends_on || []).forEach(function (dep) {
        lines.push('  ' + fromId + ' --> ' + mId('dom', dep));
      });
    });

    return { code: lines.join('\n'), nodeRoutes: nodeRoutes };
  }

  function updateGapCount(verification) {
    var el = document.getElementById('nav-gap-count');
    if (!el) return;
    var gaps = gapTotal(verification);
    el.textContent = String(gaps);
    el.hidden = false;
    el.classList.toggle('has-gaps', gaps > 0);
    el.setAttribute('aria-label', gaps === 0 ? 'No verification gaps' : String(gaps) + ' verification gaps');
  }

  function updateGapCountFromReport(report) {
    updateGapCount({
      stale: report.stale_count,
      missing: report.missing_count,
      unknown: report.unknown_count,
      malformed: report.malformed_count,
      orphans: report.orphan_count
    });
  }

  var navCountsInFlight = null;

  function refreshNavCounts() {
    if (navCountsInFlight) return navCountsInFlight;
    navCountsInFlight = api('/api/overview', { background: true })
      .then(function (ov) {
        updateNavCounts(ov);
        return ov;
      })
      .catch(function () { return null; })
      .finally(function () { navCountsInFlight = null; });
    return navCountsInFlight;
  }

  function verificationLocationsHtml(locations) {
    var list = Array.isArray(locations) ? locations : [];
    if (!list.length) return '<span class="muted">&mdash;</span>';
    return list.map(function (loc) { return fileLocationLink(loc.file, loc.line); }).join('<br>');
  }

  function verificationHashesHtml(row) {
    if (row.old_hash || row.current_hash) {
      return '<span class="hash-pair">' + esc(row.old_hash || '\u2014') + ' &rarr; ' + esc(row.current_hash || '\u2014') + '</span>';
    }
    return '<span class="muted">&mdash;</span>';
  }

  function verificationRowsTableHtml(rows, caption) {
    var list = Array.isArray(rows) ? rows : [];
    if (!list.length) return '<p class="empty-state">No verification rows.</p>';
    var html = '<div class="table-wrap"><table class="data-table">';
    if (caption) html += '<caption>' + esc(caption) + '</caption>';
    html += '<thead><tr><th scope="col">Unit</th><th scope="col">Kind</th><th scope="col">Status</th>' +
      '<th scope="col">Locations</th><th scope="col">Hash</th></tr></thead><tbody>';
    list.forEach(function (row) {
      var unit = row.unit || row.document || '\u2014';
      html += '<tr>' +
        '<td class="mono break">' + esc(unit) + '</td>' +
        '<td><span class="chip">' + esc(row.kind || '') + '</span></td>' +
        '<td>' + verifyStatusBadge(row.status) + '</td>' +
        '<td>' + verificationLocationsHtml(row.locations) + '</td>' +
        '<td>' + verificationHashesHtml(row) + '</td>' +
        '</tr>';
    });
    html += '</tbody></table></div>';
    return html;
  }

  function verificationDocumentHtml(vdoc) {
    if (!vdoc) return '<p class="empty-state">No verification data for this document.</p>';
    var html = '<div class="editor-toolbar">' +
      '<span>Status: ' + verifyStatusBadge(vdoc.status) +
      (vdoc.ok ? '' : ' <span class="badge badge-stale">gaps</span>') + '</span>' +
      '<span class="comment-meta">hash ' + hashChipHtml(vdoc.hash) +
      (vdoc.rev ? ' &middot; rev ' + esc(vdoc.rev) : '') + '</span>' +
      '</div>';
    html += verificationRowsTableHtml(vdoc.rows, 'Verification rows for ' + (vdoc.id || 'document'));
    return html;
  }

  // ---------------------------------------------------------------------------
  // Comment thread panel (WEB-CMT-001)
  // ---------------------------------------------------------------------------

  function replyHtml(reply) {
    return '<li class="reply">' +
      '<p class="comment-meta"><strong>' + esc(reply.by) + '</strong> &middot; ' + esc(reply.at || '') + '</p>' +
      '<p class="comment-body">' + esc(reply.text) + '</p>' +
      '</li>';
  }

  function commentHtml(comment) {
    var isOpen = String(comment.status || 'open').toLowerCase() !== 'resolved';
    var replies = Array.isArray(comment.replies) ? comment.replies : [];
    var html = '<article class="comment' + (isOpen ? '' : ' resolved') + '" data-comment-id="' + esc(comment.id) + '">' +
      '<div class="comment-header">' +
        '<span class="comment-meta"><strong>' + esc(comment.author) + '</strong> &middot; ' +
          '<span class="mono">' + esc(comment.id) + '</span> &middot; ' + esc(comment.at || '') + '</span>' +
        commentStatusBadge(comment.status) +
      '</div>' +
      '<p class="comment-body">' + esc(comment.text) + '</p>';
    if (replies.length) {
      html += '<ul class="replies">' + replies.map(replyHtml).join('') + '</ul>';
    }
    if (isOpen) {
      var replyInputId = nextId('reply');
      html += '<div class="comment-actions">' +
        '<form class="inline-form comment-reply-form" data-role="reply-comment" data-comment-id="' + esc(comment.id) + '" novalidate>' +
          '<label for="' + replyInputId + '">Reply to ' + esc(comment.id) + '</label>' +
          '<input type="text" id="' + replyInputId + '" name="text" required placeholder="Write a reply...">' +
          '<button type="submit" class="button button-small">Reply</button>' +
          '<button type="button" class="button button-small button-quiet" data-action="resolve-comment" data-comment-id="' + esc(comment.id) + '">Resolve</button>' +
        '</form>' +
        '<div class="form-feedback" data-role="feedback"></div>' +
        '</div>';
    }
    html += '</article>';
    return html;
  }

  function commentAddFormHtml() {
    var addId = nextId('comment');
    return '<form class="form comment-add-form" data-role="add-comment" novalidate>' +
      '<div class="field">' +
        '<label for="' + addId + '">Add a comment</label>' +
        '<textarea id="' + addId + '" name="text" rows="2" required placeholder="Leave review feedback on this target..."></textarea>' +
      '</div>' +
      '<div class="form-feedback" data-role="feedback"></div>' +
      '<div class="form-actions"><button type="submit" class="button button-primary button-small">Add comment</button></div>' +
      '</form>';
  }

  function commentsPanelInner(comments, target) {
    var list = Array.isArray(comments) ? comments : [];
    var listHtml = list.length
      ? '<div class="comment-thread">' + list.map(commentHtml).join('') + '</div>'
      : '<p class="empty-state">No comments yet on ' + esc(target) + '.</p>';
    return '<div class="stack">' +
      '<div data-role="thread-error"></div>' +
      '<div data-role="comments-list">' + listHtml + '</div>' +
      commentAddFormHtml() +
      '</div>';
  }

  function commentsCardHtml(target, comments, loadError) {
    var count = Array.isArray(comments) ? comments.length : 0;
    var inner = loadError
      ? '<div class="stack"><div data-role="thread-error"></div>' + commentAddFormHtml() + '</div>'
      : commentsPanelInner(comments, target);
    return '<section class="card">' +
      '<div class="card-header"><h2>Comments <span class="badge badge-neutral">' + esc(count) + '</span></h2></div>' +
      '<div class="comments-panel" data-comment-target="' + esc(target) + '">' + inner + '</div>' +
      '</section>';
  }

  function setupCommentsPanel(target, loadError) {
    var panel = app.querySelector('.comments-panel');
    if (!panel) return;
    if (loadError) {
      var errorEl = panel.querySelector('[data-role="thread-error"]');
      if (errorEl) showErrorIn(errorEl, loadError, 'Could not load comments.');
    }
    bindComments(panel, target);
  }

  function bindComments(panel, target) {
    if (!panel) return;
    var addForm = panel.querySelector('form[data-role="add-comment"]');
    if (addForm) {
      addForm.addEventListener('submit', async function (event) {
        event.preventDefault();
        var textarea = addForm.querySelector('textarea[name="text"]');
        var feedback = addForm.querySelector('[data-role="feedback"]');
        var text = textarea ? textarea.value.trim() : '';
        if (!text) {
          showErrorIn(feedback, { message: 'Comment text is required.' });
          if (textarea) textarea.focus();
          return;
        }
        var button = addForm.querySelector('button[type="submit"]');
        clearFeedback(feedback);
        if (button) button.disabled = true;
        try {
          await api('/api/comments', { method: 'POST', body: { target: target, text: text } });
          refreshNavCounts();
          await refreshCommentsPanel(panel, target);
        } catch (error) {
          showErrorIn(feedback, error, 'Could not add comment.');
          if (button) button.disabled = false;
        }
      });
    }

    Array.prototype.forEach.call(panel.querySelectorAll('form[data-role="reply-comment"]'), function (form) {
      form.addEventListener('submit', async function (event) {
        event.preventDefault();
        var input = form.querySelector('input[name="text"]');
        var text = input ? input.value.trim() : '';
        var commentEl = form.closest('.comment');
        var feedback = commentEl ? commentEl.querySelector('[data-role="feedback"]') : null;
        if (!text) {
          showErrorIn(feedback, { message: 'Reply text is required.' });
          if (input) input.focus();
          return;
        }
        var commentId = form.getAttribute('data-comment-id');
        var button = form.querySelector('button[type="submit"]');
        clearFeedback(feedback);
        if (button) button.disabled = true;
        try {
          await api('/api/comments/' + encodeURIComponent(commentId) + '/reply', {
            method: 'POST',
            body: { text: text }
          });
          await refreshCommentsPanel(panel, target);
        } catch (error) {
          showErrorIn(feedback, error, 'Could not add reply.');
          if (button) button.disabled = false;
        }
      });
    });

    Array.prototype.forEach.call(panel.querySelectorAll('button[data-action="resolve-comment"]'), function (button) {
      button.addEventListener('click', async function () {
        var commentId = button.getAttribute('data-comment-id');
        var commentEl = button.closest('.comment');
        var feedback = commentEl ? commentEl.querySelector('[data-role="feedback"]') : null;
        clearFeedback(feedback);
        button.disabled = true;
        try {
          await api('/api/comments/' + encodeURIComponent(commentId) + '/resolve', { method: 'POST', body: {} });
          refreshNavCounts();
          await refreshCommentsPanel(panel, target);
        } catch (error) {
          showErrorIn(feedback, error, 'Could not resolve comment.');
          button.disabled = false;
        }
      });
    });
  }

  async function refreshCommentsPanel(panel, target) {
    if (!panel || !panel.isConnected) return;
    try {
      var comments = await api(withQuery('/api/comments', { target: target }));
      if (!panel.isConnected) return;
      panel.innerHTML = commentsPanelInner(comments, target);
      bindComments(panel, target);
    } catch (error) {
      if (!panel.isConnected) return;
      var errorEl = panel.querySelector('[data-role="thread-error"]');
      if (errorEl) showErrorIn(errorEl, error, 'Could not reload comments.');
      else showToast('Could not reload comments: ' + errorMessage(error), 'error');
    }
  }

  // ---------------------------------------------------------------------------
  // Shared view helpers & Router
  // ---------------------------------------------------------------------------

  function bindRefreshButtons() {
    Array.prototype.forEach.call(app.querySelectorAll('button[data-action="refresh"]'), function (button) {
      button.addEventListener('click', function () { reloadView({ preserveScroll: true }); });
    });
  }

  function isCurrent(seq) { return seq === state.seq; }

  function pageHeaderHtml(title, subtitle, actionsHtml) {
    return '<div class="page-header">' +
      '<div><h1>' + esc(title) + '</h1>' +
      (subtitle ? '<p class="page-subtitle">' + subtitle + '</p>' : '') +
      '</div>' +
      '<div class="page-actions">' + (actionsHtml || '') + '</div>' +
      '</div>';
  }

  function refreshButtonHtml() {
    return '<button type="button" class="button button-quiet" data-action="refresh">Refresh</button>';
  }

  function parseHash() {
    var raw = window.location.hash || '#/overview';
    var hash = raw.charAt(0) === '#' ? raw.slice(1) : raw;
    if (!hash || hash === '/') hash = '/overview';
    var queryIndex = hash.indexOf('?');
    var pathPart = queryIndex >= 0 ? hash.slice(0, queryIndex) : hash;
    var query = new URLSearchParams(queryIndex >= 0 ? hash.slice(queryIndex + 1) : '');
    var parts = pathPart.split('/').filter(function (part) { return part.length > 0; }).map(function (part) {
      try { return decodeURIComponent(part); } catch (e) { return part; }
    });
    return { parts: parts, query: query };
  }

  function setActiveNav(route) {
    var name = route.parts[0] || 'overview';
    Array.prototype.forEach.call(document.querySelectorAll('.nav-link'), function (link) {
      var active = link.getAttribute('data-nav') === name;
      link.classList.toggle('active', active);
      if (active) link.setAttribute('aria-current', 'page');
      else link.removeAttribute('aria-current');
    });
  }

  async function renderRoute(options) {
    var opts = options || {};
    var seq = ++state.seq;
    if (state.routeAbort) {
      try { state.routeAbort.abort(); } catch (_) {}
      state.routeAbort = null;
    }
    if (typeof AbortController !== 'undefined') {
      state.routeAbort = new AbortController();
    }
    state.fileDirty = false;
    var route = parseHash();
    var currentScroll = window.scrollY || 0;
    setActiveNav(route);
    if (!opts.preserveScroll) window.scrollTo(0, 0);
    app.innerHTML = '<p class="loading" role="status">Loading...</p>';
    var name = route.parts[0] || 'overview';
    if (opts.refreshNav && name !== 'overview') refreshNavCounts();
    try {
      await dispatch(route, seq);
      if (!isCurrent(seq)) return;
      if (opts.preserveScroll) window.scrollTo(0, currentScroll);
    } catch (error) {
      if (!isCurrent(seq) || (error && error.aborted)) return;
      renderErrorPage(error, route);
    }
  }

  function reloadView(options) {
    var opts = Object.assign({ preserveScroll: true, refreshNav: true }, options || {});
    return renderRoute(opts);
  }

  async function dispatch(route, seq) {
    activeMermaidMounts = [];
    var name = route.parts[0] || 'overview';
    if (name === 'overview') {
      if (route.parts.length > 1) throw new ApiError(404, 'NOT_FOUND', 'View not found.');
      return renderOverview(seq);
    }
    if (name === 'domains') return route.parts[1] ? renderDomainDetail(route, seq) : renderDomainsList(seq);
    if (name === 'rules') return route.parts[1] ? renderRuleDetail(route, seq) : renderRulesList(route, seq);
    if (name === 'ingresses') return route.parts[1] ? renderIngressDetail(route, seq) : renderIngressList(seq);
    if (name === 'inbox') return route.parts[1] ? renderInboxDetail(route, seq) : renderInboxList(route, seq);
    if (name === 'decisions') return route.parts[1] ? renderDecisionDetail(route, seq) : renderDecisionsList(route, seq);
    if (name === 'files') return renderFiles(route, seq);
    if (name === 'report') {
      if (route.parts.length > 1) throw new ApiError(404, 'NOT_FOUND', 'View not found.');
      return renderImplementationReport(route, seq);
    }
    if (name === 'verify') {
      if (route.parts.length > 1) throw new ApiError(404, 'NOT_FOUND', 'View not found.');
      return renderVerify(seq);
    }
    if (name === 'comments') return renderCommentsList(route, seq);
    throw new ApiError(404, 'NOT_FOUND', 'View not found: ' + name);
  }

  // ---------------------------------------------------------------------------
  // Overview — Action Center, Domain Graph & Review Queue
  // ---------------------------------------------------------------------------

  async function renderOverview(seq) {
    var results = await Promise.all([
      api('/api/overview'),
      api(withQuery('/api/inbox', { blocking: 'true', status: 'open' })).then(function (items) {
        return { items: items };
      }).catch(function (error) { return { error: error }; }),
      api('/api/rules').catch(function () { return []; }),
      api('/api/decisions').catch(function () { return []; }),
      api('/api/domains').catch(function () { return []; })
    ]);
    if (!isCurrent(seq)) return;

    var overview = results[0] || {};
    var inboxResult = results[1] || {};
    var allRules = Array.isArray(results[2]) ? results[2] : [];
    var allDecisions = Array.isArray(results[3]) ? results[3] : [];
    var allDomains = Array.isArray(results[4]) ? results[4] : [];
    updateNavCounts(overview);

    var rules = overview.rules || {};
    var inbox = overview.inbox || {};
    var decisions = overview.decisions || {};
    var verification = overview.verification || {};
    var comments = overview.comments || {};

    var totalRules = Number(rules.total) || 0;
    var validatedRules = Number(rules.validated) || 0;
    var pct = totalRules > 0 ? Math.min(100, Math.max(0, Math.round((validatedRules / totalRules) * 100))) : 0;
    var gaps = gapTotal(verification);

    var reviewableRules = allRules.filter(function (r) {
      var st = String(r.status || '').toLowerCase();
      return st === 'draft' || st === 'extracted' || (st === 'validated' && !r.fresh);
    });
    var proposedDecisions = allDecisions.filter(function (d) {
      return String(d.status || '').toLowerCase() === 'proposed' || String(d.status || '').toLowerCase() === 'draft';
    });

    var blockingItems = (!inboxResult.error && Array.isArray(inboxResult.items))
      ? inboxResult.items.filter(function (item) { return item && item.blocking && item.status === 'open'; })
      : [];

    var blockingHtml = inboxResult.error
      ? '<div id="overview-inbox-error"></div>'
      : (!blockingItems.length
        ? '<p class="empty-state">No open blocking inbox items.</p>'
        : '<ul class="entry-list">' + blockingItems.slice(0, 6).map(function (item) {
            return '<li class="entry">' +
              '<p class="entry-title"><a class="mono" href="#/inbox/' + esc(encodeURIComponent(item.id)) + '">' + esc(item.id) + '</a> &middot; ' + esc(item.title || '') + '</p>' +
              '<p class="entry-meta">' + inboxStatusBadge(item.status) + ' ' + kindBadge(item.kind) + ' ' + blockingBadge(item.blocking) +
                ' <span>assigned to <strong>' + esc(item.assigned_to || '') + '</strong></span></p>' +
            '</li>';
          }).join('') + '</ul>');

    var rulesQueueHtml = !reviewableRules.length
      ? '<p class="empty-state">All active rules are validated and fresh.</p>'
      : '<ul class="entry-list">' + reviewableRules.slice(0, 6).map(function (r) {
          return '<li class="entry">' +
            '<div class="entry-head">' +
              '<a class="mono" style="font-weight:650" href="#/rules/' + esc(encodeURIComponent(r.id)) + '" data-start-rule="' + esc(r.id) + '">' + esc(r.id) + '</a>' +
              '<span>' + ruleStatusBadge(r) + ' ' + blockingBadge(r.blocking) + '</span>' +
            '</div>' +
            '<p class="small" style="margin:0"><a href="#/rules/' + esc(encodeURIComponent(r.id)) + '" data-start-rule="' + esc(r.id) + '" style="color:var(--text)">' + esc(r.title || '') + '</a></p>' +
          '</li>';
        }).join('') + '</ul>';

    var decisionsQueueHtml = !proposedDecisions.length
      ? '<p class="empty-state">No proposed decisions awaiting acceptance.</p>'
      : '<ul class="entry-list">' + proposedDecisions.slice(0, 5).map(function (d) {
          return '<li class="entry">' +
            '<div class="entry-head">' +
              '<a class="mono" style="font-weight:650" href="#/decisions/' + esc(encodeURIComponent(d.id)) + '">' + esc(d.id) + '</a>' +
              '<span>' + decisionStatusBadge(d) + '</span>' +
            '</div>' +
            '<p class="small" style="margin:0"><a href="#/decisions/' + esc(encodeURIComponent(d.id)) + '" style="color:var(--text)">' + esc(d.title || '') + '</a></p>' +
          '</li>';
        }).join('') + '</ul>';

    var startReviewCta = reviewableRules.length
      ? '<button type="button" class="button button-brass" id="start-rule-queue">Start review queue (' + esc(reviewableRules.length) + ') &rarr;</button>'
      : (proposedDecisions.length
        ? '<button type="button" class="button button-brass" id="start-decision-queue">Review decisions (' + esc(proposedDecisions.length) + ') &rarr;</button>'
        : '<span class="badge badge-ok">All clear</span>');

    var html = pageHeaderHtml(
      'Overview',
      esc(overview.domains || 0) + ' domains &middot; ' + esc(overview.ingress || 0) + ' ingress points &middot; live repository state',
      refreshButtonHtml()
    ) +
      '<div class="stack">' +
        '<section class="card hero-progress">' +
          '<div class="hero-progress-main">' +
            '<div class="card-header" style="margin-bottom:0.25rem"><h2>Validation progress</h2><span class="mono small" style="font-weight:700">' + esc(pct) + '%</span></div>' +
            '<div class="progress" role="progressbar" aria-valuemin="0" aria-valuemax="100" aria-valuenow="' + esc(pct) + '" aria-label="Validated rules">' +
              '<div class="progress-bar" style="width:' + esc(pct) + '%"></div>' +
            '</div>' +
            '<div class="progress-label"><span><strong>' + esc(validatedRules) + '</strong> of ' + esc(totalRules) + ' rules validated</span>' +
              '<span>' + esc(rules.draft || 0) + ' draft' + ((rules.extracted || 0) > 0 ? ' &middot; ' + esc(rules.extracted) + ' extracted' : '') + ' &middot; ' + esc(decisions.proposed || 0) + ' proposed decisions</span></div>' +
          '</div>' +
          '<div>' + startReviewCta + '</div>' +
        '</section>' +

        '<section class="stats-grid" aria-label="Repository counts">' +
          '<a class="stat-card" href="#/domains">' +
            '<div class="stat-head"><span>Domains</span><span>&rarr;</span></div>' +
            '<p class="stat-value">' + esc(overview.domains || 0) + '</p>' +
            '<div class="stat-meta"><span>Ingress: <strong>' + esc(overview.ingress || 0) + '</strong></span><span>Architecture graph</span></div>' +
          '</a>' +
          '<a class="stat-card" href="#/rules?status=review">' +
            '<div class="stat-head"><span>Rules</span><span>&rarr;</span></div>' +
            '<p class="stat-value">' + esc(rules.total || 0) + '</p>' +
            '<div class="stat-meta"><span>Validated: <strong>' + esc(rules.validated || 0) + '</strong></span><span>Draft: <strong>' + esc(rules.draft || 0) + '</strong>' + ((rules.extracted || 0) > 0 ? ' &middot; Ext: <strong>' + esc(rules.extracted) + '</strong>' : '') + '</span></div>' +
          '</a>' +
          '<a class="stat-card' + ((inbox.blocking || 0) > 0 ? ' stat-card--alert' : '') + '" href="#/inbox?status=open">' +
            '<div class="stat-head"><span>Inbox</span><span>&rarr;</span></div>' +
            '<p class="stat-value">' + esc(inbox.open || 0) + ' <span class="small muted" style="font-weight:500">open</span></p>' +
            '<div class="stat-meta"><span>Blocking: <strong>' + esc(inbox.blocking || 0) + '</strong></span><span>Answered: <strong>' + esc(inbox.answered || 0) + '</strong></span></div>' +
          '</a>' +
          '<a class="stat-card" href="#/decisions?status=proposed">' +
            '<div class="stat-head"><span>Decisions</span><span>&rarr;</span></div>' +
            '<p class="stat-value">' + esc(decisions.total || 0) + '</p>' +
            '<div class="stat-meta"><span>Proposed: <strong>' + esc(decisions.proposed || 0) + '</strong></span><span>Accepted: <strong>' + esc(decisions.accepted || 0) + '</strong></span></div>' +
          '</a>' +
          '<a class="stat-card' + (gaps > 0 ? ' stat-card--alert' : ' stat-card--ok') + '" href="#/report">' +
            '<div class="stat-head"><span>Implementation</span><span>&rarr;</span></div>' +
            '<p class="stat-value">' + esc(gaps) + ' <span class="small muted" style="font-weight:500">gaps</span></p>' +
            '<div class="stat-meta"><span>Stale: <strong>' + esc(verification.stale || 0) + '</strong></span><span>Missing: <strong>' + esc(verification.missing || 0) + '</strong></span></div>' +
          '</a>' +
        '</section>' +

        (allDomains.length ? '<section class="card">' + mermaidWidgetHtml('overview-domains', 'Domain architecture (click a domain to inspect)', '<a class="button button-small" href="#/domains">All domains &rarr;</a>') + '</section>' : '') +

        '<div class="overview-columns">' +
          '<div class="stack">' +
            '<section class="card">' +
              '<div class="card-header"><h2>Open blocking inbox</h2><a class="small" href="#/inbox?status=open&amp;blocking=true">View all &rarr;</a></div>' +
              blockingHtml +
            '</section>' +
            '<section class="card">' +
              '<div class="card-header"><h2>Proposed decisions</h2><a class="small" href="#/decisions?status=proposed">View all &rarr;</a></div>' +
              decisionsQueueHtml +
            '</section>' +
          '</div>' +
          '<section class="card">' +
            '<div class="card-header"><h2>Rules awaiting review</h2><a class="small" href="#/rules?status=review">View all (' + esc(reviewableRules.length) + ') &rarr;</a></div>' +
            rulesQueueHtml +
          '</section>' +
        '</div>' +
      '</div>';

    app.innerHTML = html;
    bindRefreshButtons();

    if (allDomains.length) {
      var g = buildDomainsMermaid(allDomains, 'LR', null);
      renderMermaidBox('overview-domains', g.code, { nodeRoutes: g.nodeRoutes });
    }

    if (inboxResult.error) {
      var inboxError = document.getElementById('overview-inbox-error');
      if (inboxError) showErrorIn(inboxError, inboxResult.error, 'Could not load open blocking inbox items.');
    }

    var startRulesBtn = document.getElementById('start-rule-queue');
    if (startRulesBtn) {
      startRulesBtn.addEventListener('click', function () {
        state.queue = makeQueue('rule', 'Review queue', reviewableRules);
        window.location.hash = '#/rules/' + encodeURIComponent(reviewableRules[0].id);
      });
    }

    var startDecBtn = document.getElementById('start-decision-queue');
    if (startDecBtn) {
      startDecBtn.addEventListener('click', function () {
        state.queue = makeQueue('decision', 'Review decisions', proposedDecisions);
        window.location.hash = '#/decisions/' + encodeURIComponent(proposedDecisions[0].id);
      });
    }

    Array.prototype.forEach.call(app.querySelectorAll('[data-start-rule]'), function (a) {
      a.addEventListener('click', function () {
        state.queue = makeQueue('rule', 'Review queue', reviewableRules);
      });
    });
  }

  // ---------------------------------------------------------------------------
  // Rules list & detail views (WEB-RULE-001)
  // ---------------------------------------------------------------------------

  async function renderRulesList(route, seq) {
    var rules = await api('/api/rules');
    if (!isCurrent(seq)) return;
    var list = Array.isArray(rules) ? rules : [];
    var domains = [];
    list.forEach(function (rule) {
      if (rule.domain && domains.indexOf(rule.domain) === -1) domains.push(rule.domain);
    });
    domains.sort();

    var current = {
      filter: route.query.get('filter') || '',
      domain: domains.indexOf(route.query.get('domain') || '') !== -1 ? (route.query.get('domain') || '') : '',
      status: ['','review','draft','extracted','validated','changed','deprecated'].indexOf((route.query.get('status') || '').toLowerCase()) !== -1
        ? (route.query.get('status') || '').toLowerCase() : ''
    };

    var counts = { all: list.length, review: 0, draft: 0, extracted: 0, validated: 0, changed: 0, deprecated: 0 };
    list.forEach(function (r) {
      var st = String(r.status || '').toLowerCase();
      if (st === 'draft') {
        counts.draft += 1;
        counts.review += 1;
      } else if (st === 'extracted') {
        counts.extracted += 1;
        counts.review += 1;
      } else if (st === 'deprecated') {
        counts.deprecated += 1;
      } else if (st === 'validated') {
        counts.validated += 1;
        if (!r.fresh) {
          counts.changed += 1;
          counts.review += 1;
        }
      }
    });

    function filteredRules() {
      var q = current.filter.trim().toLowerCase();
      return list.filter(function (rule) {
        if (current.domain && rule.domain !== current.domain) return false;
        var st = String(rule.status || '').toLowerCase();
        if (current.status === 'review') {
          if (!(st === 'draft' || st === 'extracted' || (st === 'validated' && !rule.fresh))) return false;
        } else if (current.status === 'changed') {
          if (st !== 'validated' || rule.fresh) return false;
        } else if (current.status && st !== current.status) {
          return false;
        }
        if (q) {
          var hay = (String(rule.id || '') + ' ' + String(rule.title || '') + ' ' + String(rule.domain || '')).toLowerCase();
          if (hay.indexOf(q) === -1) return false;
        }
        return true;
      });
    }

    function renderTable() {
      var items = filteredRules();
      var results = document.getElementById('rules-results');
      var reviewBtn = document.getElementById('rules-start-review');
      if (reviewBtn) {
        reviewBtn.disabled = !items.length;
        reviewBtn.textContent = items.length ? 'Review (' + items.length + ') \u2192' : 'Review';
      }
      if (!results) return;
      if (!items.length) {
        results.innerHTML = '<p class="empty-state">' + (list.length ? 'No rules match the current filters.' : 'No rules in the repository.') + '</p>';
        return;
      }
      var rows = items.map(function (rule) {
        var href = '#/rules/' + encodeURIComponent(rule.id);
        return '<tr>' +
          '<td class="id-cell"><a href="' + esc(href) + '" data-rule-id="' + esc(rule.id) + '">' + esc(rule.id) + '</a> ' + blockingBadge(rule.blocking) + '</td>' +
          '<td><a href="' + esc(href) + '" data-rule-id="' + esc(rule.id) + '" style="color:var(--text)">' + esc(rule.title || '') + '</a></td>' +
          '<td><span class="chip">' + esc(rule.domain || '') + '</span></td>' +
          '<td>' + ruleStatusBadge(rule) + '</td>' +
          '<td class="nowrap mono muted">r' + esc(rule.rev != null ? rule.rev : '') + '</td>' +
          '</tr>';
      }).join('');
      results.innerHTML = '<div class="table-wrap"><table class="data-table">' +
        '<caption>' + esc(items.length) + ' of ' + esc(list.length) + ' rules</caption>' +
        '<thead><tr><th scope="col">Identifier</th><th scope="col">Title</th><th scope="col">Domain</th>' +
        '<th scope="col">Status</th><th scope="col">Rev</th></tr></thead>' +
        '<tbody>' + rows + '</tbody></table></div>';

      Array.prototype.forEach.call(results.querySelectorAll('[data-rule-id]'), function (a) {
        a.addEventListener('click', function () {
          var label = current.domain ? ('Domain: ' + current.domain) : 'Rules';
          state.queue = makeQueue('rule', label, items);
        });
      });
    }

    var statusTabs = [
      { key: '', label: 'All', count: counts.all },
      { key: 'review', label: 'To review', count: counts.review },
      { key: 'draft', label: 'Draft', count: counts.draft },
      { key: 'extracted', label: 'Extracted', count: counts.extracted },
      { key: 'validated', label: 'Validated', count: counts.validated },
      { key: 'changed', label: 'Changed', count: counts.changed },
      { key: 'deprecated', label: 'Deprecated', count: counts.deprecated }
    ];

    var domainOptions = '<option value="">All domains</option>' + domains.map(function (d) {
      return '<option value="' + esc(d) + '"' + (d === current.domain ? ' selected' : '') + '>' + esc(d) + '</option>';
    }).join('');

    app.innerHTML = pageHeaderHtml(
      'Rules',
      esc(list.length) + ' business rules across ' + esc(domains.length) + ' domains',
      '<button type="button" class="button button-brass" id="rules-start-review">Review &rarr;</button>' + refreshButtonHtml()
    ) +
      '<section class="card">' +
        '<div class="toolbar-row">' +
          '<div class="pill-tabs" role="tablist" aria-label="Filter by status">' +
            statusTabs.map(function (t) {
              return '<button type="button" role="tab" class="pill-tab" data-status="' + esc(t.key) + '" aria-selected="' + String(current.status === t.key) + '">' +
                esc(t.label) + ' <span class="pill-count">' + esc(t.count) + '</span></button>';
            }).join('') +
          '</div>' +
          '<div class="filter-bar" style="margin-bottom:0; flex:1; justify-content:flex-end;">' +
            '<div class="field" style="max-width:240px;"><input type="search" id="rules-filter" value="' + esc(current.filter) + '" placeholder="Filter by ID or title..." aria-label="Search rules"></div>' +
            '<div class="field field-compact"><select id="rules-domain" aria-label="Filter by domain">' + domainOptions + '</select></div>' +
          '</div>' +
        '</div>' +
        '<div id="rules-results"></div>' +
      '</section>';

    bindRefreshButtons();
    renderTable();

    function syncAndRender() {
      writeHashQuery('/rules', { filter: current.filter.trim(), domain: current.domain, status: current.status });
      renderTable();
    }

    Array.prototype.forEach.call(app.querySelectorAll('[data-status]'), function (btn) {
      btn.addEventListener('click', function () {
        current.status = btn.getAttribute('data-status') || '';
        Array.prototype.forEach.call(app.querySelectorAll('[data-status]'), function (b) {
          b.setAttribute('aria-selected', String(b === btn));
        });
        syncAndRender();
      });
    });

    document.getElementById('rules-filter').addEventListener('input', debounce(function (e) {
      current.filter = e.target.value;
      syncAndRender();
    }, 120));
    document.getElementById('rules-domain').addEventListener('change', function (e) {
      current.domain = e.target.value;
      syncAndRender();
    });
    document.getElementById('rules-start-review').addEventListener('click', function () {
      var items = filteredRules();
      if (!items.length) return;
      var label = current.domain ? ('Domain: ' + current.domain) : 'Rules';
      state.queue = makeQueue('rule', label, items);
      window.location.hash = '#/rules/' + encodeURIComponent(items[0].id);
    });
  }

  function verifyChipsHtml(verify) {
    if (!Array.isArray(verify) || !verify.length) return '';
    return '<div style="margin-top:0.5rem; display:flex; gap:0.35rem; align-items:center; flex-wrap:wrap;">' +
      '<span class="small muted">Verify:</span> ' +
      verify.map(function (v) { return '<span class="chip">' + esc(v) + '</span>'; }).join('') +
      '</div>';
  }

  function linksListHtml(links) {
    var list = Array.isArray(links) ? links : [];
    if (!list.length) return '<p class="empty-state">No links.</p>';
    return '<div class="links-grid">' + list.map(function (link) {
      return '<div class="link-pill">' +
        '<span class="link-pill-type">' + esc(link.type || 'link') + '</span>' +
        documentLink(link.target) +
      '</div>';
    }).join('') + '</div>';
  }

  function blockingBannerHtml(refs) {
    var list = Array.isArray(refs) ? refs : [];
    if (!list.length) return '';
    return '<section class="banner banner-error" role="alert">' +
      '<p style="font-weight:650; margin-bottom:0.4rem;">Blocked by ' + esc(list.length) + ' open inbox item(s)</p>' +
      '<ul class="plain-list">' + list.map(function (ref) {
        return '<li><a class="mono" href="#/inbox/' + esc(encodeURIComponent(ref.id)) + '" style="color:inherit;text-decoration:underline">' +
          esc(ref.id) + '</a> &mdash; ' + esc(ref.title || '') + ' ' + inboxStatusBadge(ref.status) + '</li>';
      }).join('') + '</ul></section>';
  }

  async function renderRuleDetail(route, seq) {
    var id = route.parts[1];
    var rule = await api('/api/rules/' + encodeURIComponent(id));
    if (!isCurrent(seq)) return;

    var terms = prepareTerms(rule.terms);
    var invariants = Array.isArray(rule.invariants) ? rule.invariants : [];
    var scenarios = Array.isArray(rule.scenarios) ? rule.scenarios : [];
    var errors = Array.isArray(rule.errors) ? rule.errors : [];
    var links = Array.isArray(rule.links) ? rule.links : [];
    var blocking = Array.isArray(rule.blocking) ? rule.blocking : [];
    var hasBlocking = blocking.length > 0;
    var q = queueNeighbors('rule', rule.id);
    var rdiff = rule.review_diff || null;
    var hasDiff = !!rdiff;
    var udiff = indexUnitDiffs(rdiff);
    var stmtDiff = rdiff && rdiff.fields && rdiff.fields.statement ? rdiff.fields.statement : null;
    var titleDiff = rdiff && rdiff.fields && rdiff.fields.title ? rdiff.fields.title : null;

    var invChanged = invariants.some(function (inv) { return !!udiff.byId[inv.id]; }) || udiff.removedByKind.invariant.length > 0;
    var scenChanged = scenarios.some(function (sc) { return !!udiff.byId[sc.id]; }) || udiff.removedByKind.scenario.length > 0;
    var errChanged = errors.some(function (ec) { return !!udiff.byId[ec.id]; }) || udiff.removedByKind.error.length > 0;
    var termsChanged = !!(rdiff && ((rdiff.added_terms && rdiff.added_terms.length) || (rdiff.removed_terms && rdiff.removed_terms.length)));
    var linksChanged = !!(rdiff && ((rdiff.added_links && rdiff.added_links.length) || (rdiff.removed_links && rdiff.removed_links.length)));

    var invCards = invariants.map(function (inv) { return invariantCardHtml(inv, terms, rule.unit_hashes, udiff.byId[inv.id], hasDiff); })
      .concat(udiff.removedByKind.invariant.map(function (u) { return invariantCardHtml({ id: u.id, text: u.before_text }, terms, rule.unit_hashes, u, hasDiff); }));
    var invariantHtml = invCards.length
      ? '<ul class="spec-card-list">' + invCards.join('') + '</ul>'
      : '<p class="empty-state">No invariants.</p>';

    var scenCards = scenarios.map(function (sc) { return scenarioCardHtml(sc, terms, rule.unit_hashes, udiff.byId[sc.id], hasDiff); })
      .concat(udiff.removedByKind.scenario.map(function (u) { return scenarioCardHtml({ id: u.id }, terms, rule.unit_hashes, u, hasDiff); }));
    var scenarioHtml = scenCards.length
      ? '<ul class="spec-card-list">' + scenCards.join('') + '</ul>'
      : '<p class="empty-state">No scenarios.</p>';

    var errCards = errors.map(function (err) { return errorCardHtml(err, terms, rule.unit_hashes, udiff.byId[err.id], hasDiff); })
      .concat(udiff.removedByKind.error.map(function (u) { return errorCardHtml({ id: u.id }, terms, rule.unit_hashes, u, hasDiff); }));
    var errorHtml = errCards.length
      ? '<ul class="spec-card-list">' + errCards.join('') + '</ul>'
      : '<p class="empty-state">No error cases.</p>';

    var statementProseHtml = stmtDiff
      ? inlineWordDiffHtml(stmtDiff.before, stmtDiff.after, terms)
      : formatInlineCode(rule.statement || '', terms);

    var termDiffHtml = termsChanged
      ? '<div class="review-diff-chips" style="margin-top:0.55rem">' +
          (rdiff.added_terms || []).map(function (t) { return '<span class="badge badge-ok">+ ' + esc(t) + '</span>'; }).join(' ') +
          (rdiff.removed_terms || []).map(function (t) { return '<span class="badge badge-missing">&minus; ' + esc(t) + '</span>'; }).join(' ') +
        '</div>'
      : '';
    var linkDiffHtml = linksChanged
      ? '<div class="review-diff-chips" style="margin-bottom:0.65rem">' +
          (rdiff.added_links || []).map(function (l) { return '<span class="badge badge-ok">+ ' + esc(l.type) + ' ' + esc(l.target) + '</span>'; }).join(' ') +
          (rdiff.removed_links || []).map(function (l) { return '<span class="badge badge-missing">&minus; ' + esc(l.type) + ' ' + esc(l.target) + '</span>'; }).join(' ') +
        '</div>'
      : '';

    var unitHashKeys = rule.unit_hashes ? Object.keys(rule.unit_hashes).sort() : [];
    var unitHashesHtml = unitHashKeys.length
      ? '<details style="margin-top:0.75rem"><summary class="small muted" style="cursor:pointer">Unit hashes (' + esc(unitHashKeys.length) + ')</summary>' +
        '<dl class="kv" style="margin-top:0.5rem">' + unitHashKeys.map(function (key) {
          return '<dt class="mono">' + esc(key) + '</dt><dd>' + hashChipHtml(rule.unit_hashes[key]) + '</dd>';
        }).join('') + '</dl></details>'
      : '';

    var subtitle = '<span class="mono" style="font-weight:650">' + esc(rule.id) + '</span>' +
      (rule.domain ? '<a class="chip" href="#/domains/' + esc(encodeURIComponent(rule.domain)) + '">' + esc(rule.domain) + '</a>' : '') +
      '<span class="mono small">rev ' + esc(rule.rev) + '</span>' +
      ruleStatusBadge(rule) + ' ' + blockingBadge(hasBlocking);

    var html = breadcrumbWithQueueHtml('#/rules', 'Rules', 'rule', rule.id) +
      pageHeaderHtml(rule.title || rule.id, subtitle, refreshButtonHtml()) +
      '<div class="detail-layout">' +
        '<div class="detail-main">' +
          blockingBannerHtml(blocking) +
          reviewDiffBannerHtml(rdiff) +
          (titleDiff ? '<section class="card spec-card--diff-modified"><h2>Title ' + diffStatusBadge(titleDiff.status) + '</h2><p class="statement-prose" style="margin:0">' + inlineWordDiffHtml(titleDiff.before, titleDiff.after, terms) + '</p></section>' : '') +
          '<section class="card' + (stmtDiff ? ' card--diff-modified' : (hasDiff && !termsChanged ? ' diff-unchanged' : '')) + '">' +
            '<h2>Statement' + (stmtDiff ? ' ' + diffStatusBadge(stmtDiff.status) : '') + '</h2>' +
            '<p class="statement-prose">' + statementProseHtml + '</p>' +
            termDiffHtml +
            (terms.length ? '<h3 class="section-title">Glossary terms (hover or focus for definitions)</h3>' + termsListHtml(terms) : '') +
          '</section>' +
          '<section class="card' + (hasDiff && !invChanged ? ' diff-unchanged' : '') + '"><h2>Invariants <span class="badge badge-neutral">' + esc(invariants.length) + '</span></h2>' + invariantHtml + '</section>' +
          '<section class="card' + (hasDiff && !scenChanged ? ' diff-unchanged' : '') + '"><h2>Scenarios <span class="badge badge-neutral">' + esc(scenarios.length) + '</span></h2>' + scenarioHtml + '</section>' +
          '<section class="card' + (hasDiff && !errChanged ? ' diff-unchanged' : '') + '"><h2>Error cases <span class="badge badge-neutral">' + esc(errors.length) + '</span></h2>' + errorHtml + '</section>' +
          (rule.interaction ? '<section class="card' + (hasDiff && !(rdiff.fields && rdiff.fields.interaction) ? ' diff-unchanged' : '') + '">' + mermaidWidgetHtml('rule-interaction', 'Interaction diagram', '') + '</section>' : '') +
          '<section class="card' + (hasDiff && !linksChanged ? ' diff-unchanged' : '') + '">' +
            linkDiffHtml +
            (links.length
              ? mermaidWidgetHtml('rule-links-graph', 'Links & relationships', '') + '<div style="margin-top:0.85rem">' + linksListHtml(links) + '</div>'
              : '<h2>Links</h2>' + linksListHtml(links)) +
          '</section>' +
          '<section class="card' + (hasDiff ? ' diff-unchanged' : '') + '">' +
            '<div class="card-header"><h2>Verification</h2><a class="small" href="#/verify">Full report &rarr;</a></div>' +
            verificationDocumentHtml(rule.verification) +
          '</section>' +
          commentsCardHtml(rule.id, rule.comments, null) +
        '</div>' +

        '<aside class="detail-rail">' +
          (function () {
            var isDeprecated = rule.status === 'deprecated';
            var needsReview = !isDeprecated && !(rule.status === 'validated' && rule.fresh);
            var reviewCard = needsReview
              ? '<section class="rail-card rail-card--review">' +
                  '<h2>Human review</h2>' +
                  '<p class="small muted" style="margin-bottom:0.75rem">Validation seals the current semantic and glossary hashes.</p>' +
                  '<div class="rail-actions">' +
                    (q && q.next
                      ? '<button type="button" class="button button-brass button-block" id="rule-validate-next">Validate &amp; Next &rarr;</button>'
                      : (q ? '<button type="button" class="button button-brass button-block" id="rule-validate-next">Validate &amp; Finish &#10003;</button>' : '')) +
                    '<div class="rail-actions-row">' +
                      '<button type="button" class="button button-primary" id="rule-validate-button">Validate</button>' +
                      '<button type="button" class="button button-danger" id="rule-reject-button">Reject</button>' +
                    '</div>' +
                  '</div>' +
                  '<div id="review-feedback" class="form-feedback" style="margin-top:0.65rem"></div>' +
                '</section>'
              : '';
            var quickCard = '<section class="rail-card">' +
              '<h3>Quick actions</h3>' +
              '<div class="rail-actions">' +
                '<button type="button" class="button button-quiet button-small button-block" id="rule-edit-yaml">Edit YAML in Files</button>' +
                '<button type="button" class="button button-quiet button-small button-block" id="rule-open-inbox">Open inbox question</button>' +
                (!needsReview && !isDeprecated
                  ? '<button type="button" class="button button-quiet button-small button-block" id="rule-reject-button">Reject / Reopen</button>'
                  : '') +
              '</div>' +
              (!needsReview && !isDeprecated ? '<div id="review-feedback" class="form-feedback" style="margin-top:0.5rem"></div>' : '') +
            '</section>';
            var tocSlot = '<div id="rule-toc-slot">' + queueTocCardHtml('rule', rule.id) + '</div>';
            return needsReview ? (reviewCard + quickCard + tocSlot) : (tocSlot + quickCard);
          }()) +

          '<section class="rail-card">' +
            '<h3>Metadata &amp; hashes</h3>' +
            '<dl class="kv">' +
              '<dt>Status</dt><dd>' + ruleStatusBadge(rule) + '</dd>' +
              '<dt>Revision</dt><dd class="mono">' + esc(rule.rev != null ? rule.rev : '') + '</dd>' +
              '<dt>Semantic</dt><dd>' + hashChipHtml(rule.semantic_hash) + '</dd>' +
              '<dt>Validated</dt><dd>' + hashChipHtml(rule.validated_hash, 'Not validated') + '</dd>' +
              '<dt>Glossary</dt><dd>' + hashChipHtml(rule.glossary_hash, 'Not recorded') + '</dd>' +
            '</dl>' +
            unitHashesHtml +
          '</section>' +
        '</aside>' +
      '</div>';

    app.innerHTML = html;
    bindRefreshButtons();
    bindReviewDiffControls();
    setupCommentsPanel(rule.id, null);
    bindRuleReviewActions(rule, q);
    scrollCurrentTocItem();

    if (!q && rule.domain) {
      api('/api/domains/' + encodeURIComponent(rule.domain)).then(function (dom) {
        if (!isCurrent(seq) || !dom || !Array.isArray(dom.rules) || !dom.rules.length) return;
        var slot = document.getElementById('rule-toc-slot');
        if (!slot) return;
        var domLabel = 'Domain: ' + rule.domain;
        slot.innerHTML = queueTocCardHtml('rule', rule.id, domLabel, dom.rules);
        scrollCurrentTocItem();
        Array.prototype.forEach.call(slot.querySelectorAll('[data-toc-id]'), function (a) {
          a.addEventListener('click', function () {
            state.queue = makeQueue('rule', domLabel, dom.rules);
          });
        });
      }).catch(function () {});
    }

    document.getElementById('rule-edit-yaml').addEventListener('click', function () { openYamlForDocument(rule.id); });
    document.getElementById('rule-open-inbox').addEventListener('click', function () { openNewInboxModal(rule.id); });

    if (rule.interaction) {
      renderMermaidBox('rule-interaction', String(rule.interaction).trim(), {});
    }
    if (links.length) {
      var dark = isDarkModeActive();
      var rLines = ['flowchart LR'];
      rLines.push(dark
        ? '  classDef focus fill:#2f2410,stroke:#e2b466,color:#fef3c7,stroke-width:2.5px'
        : '  classDef focus fill:#fef3c7,stroke:#c8923b,color:#0b192c,stroke-width:2.5px');
      var selfNode = mId('doc', rule.id);
      rLines.push('  ' + selfNode + '["' + mLabel(rule.id) + '"]:::focus');
      var rRoutes = {};
      links.forEach(function (l) {
        var targetNode = mId('doc', l.target);
        rLines.push('  ' + targetNode + '["' + mLabel(l.target) + '"]');
        rLines.push('  ' + selfNode + ' -->|"' + mLabel(l.type || 'link') + '"| ' + targetNode);
        var rt = documentRoute(l.target);
        if (rt) rRoutes[targetNode] = rt;
      });
      renderMermaidBox('rule-links-graph', rLines.join('\n'), { nodeRoutes: rRoutes });
    }
  }

  function renderReviewQueueComplete(kind, reviewedIds) {
    var count = Array.isArray(reviewedIds) ? reviewedIds.length : 1;
    var isRule = kind === 'rule';
    var noun = isRule ? (count > 1 ? 'rules' : 'rule') : (count > 1 ? 'decisions' : 'decision');
    var listHref = isRule ? '#/rules' : '#/decisions';
    var listLabel = isRule ? 'All rules' : 'All decisions';
    var itemsHtml = (Array.isArray(reviewedIds) && reviewedIds.length)
      ? '<div class="review-diff-chips" style="justify-content:center; margin-top:0.85rem">' +
          reviewedIds.map(function (id) {
            var href = (isRule ? '#/rules/' : '#/decisions/') + encodeURIComponent(id);
            return '<a class="chip mono" href="' + esc(href) + '">' + esc(id) + '</a>';
          }).join(' ') +
        '</div>'
      : '';
    state.queue = null;
    app.innerHTML =
      '<div class="stack" style="max-width:640px; margin:2rem auto;">' +
        '<section class="card" style="text-align:center; padding:2.2rem 1.75rem;">' +
          '<div style="font-size:2.2rem; color:var(--success); margin-bottom:0.5rem" aria-hidden="true">&#10003;</div>' +
          '<h1 style="margin:0 0 0.45rem">Review queue complete</h1>' +
          '<p class="muted" style="margin:0">You finished reviewing <strong>' + esc(count) + ' ' + esc(noun) + '</strong> in this queue.</p>' +
          itemsHtml +
          '<div class="form-actions" style="justify-content:center; margin-top:1.4rem;">' +
            '<a class="button button-primary" href="#/overview">Back to overview</a>' +
            '<a class="button button-quiet" href="' + esc(listHref) + '">' + esc(listLabel) + '</a>' +
            '<a class="button button-quiet" href="#/inbox?status=open">Open inbox</a>' +
          '</div>' +
        '</section>' +
      '</div>';
  }

  function bindRuleReviewActions(rule, queueInfo) {
    var validateBtn = document.getElementById('rule-validate-button');
    var validateNextBtn = document.getElementById('rule-validate-next');
    var rejectBtn = document.getElementById('rule-reject-button');
    var feedback = document.getElementById('review-feedback');

    function setBusy(busy) {
      if (validateBtn) validateBtn.disabled = busy;
      if (validateNextBtn) validateNextBtn.disabled = busy;
      if (rejectBtn) rejectBtn.disabled = busy;
    }

    async function doValidate(advance) {
      var isFinal = Boolean(advance && queueInfo && !queueInfo.next);
      var confirmed = await askConfirm({
        title: 'Validate rule ' + rule.id,
        message: 'Record human validation for ' + rule.id + '? The current semantic hash (' + (rule.semantic_hash || '') + ') becomes the validated hash.',
        confirmText: isFinal ? 'Validate & Finish' : (advance ? 'Validate & Next' : 'Validate rule')
      });
      if (!confirmed) return;
      clearFeedback(feedback);
      setBusy(true);
      try {
        var outcome = await performReview(function (token) {
          return api('/api/rules/' + encodeURIComponent(rule.id) + '/validate', { method: 'POST', body: {}, token: token });
        });
        if (outcome.cancelled) { setBusy(false); return; }
        if (outcome.value) updateQueueItemStatus('rule', outcome.value);
        showToast('Rule ' + rule.id + ' validated.', 'success');
        refreshNavCounts();
        if (advance && queueInfo && queueInfo.next) {
          window.location.hash = '#/rules/' + encodeURIComponent(queueInfo.next);
        } else if (queueInfo && !queueInfo.next) {
          var ids = (state.queue && Array.isArray(state.queue.ids)) ? state.queue.ids.slice() : [rule.id];
          renderReviewQueueComplete('rule', ids);
        } else {
          await reloadView({ preserveScroll: true });
        }
      } catch (error) {
        showErrorIn(feedback, error, 'Validation failed.');
        setBusy(false);
      }
    }

    if (validateBtn) validateBtn.addEventListener('click', function () { doValidate(false); });
    if (validateNextBtn) validateNextBtn.addEventListener('click', function () { doValidate(true); });

    if (rejectBtn) {
      rejectBtn.addEventListener('click', async function () {
        var reason = await askReason({
          title: 'Reject rule ' + rule.id,
          message: 'A rejection returns the rule to draft and adds the reason as an open comment.',
          confirmText: 'Reject rule',
          label: 'Rejection reason',
          danger: true
        });
        if (!reason) return;
        clearFeedback(feedback);
        setBusy(true);
        try {
          var outcome = await performReview(function (token) {
            return api('/api/rules/' + encodeURIComponent(rule.id) + '/reject', {
              method: 'POST', body: { reason: reason }, token: token
            });
          });
          if (outcome.cancelled) { setBusy(false); return; }
          if (outcome.value) updateQueueItemStatus('rule', outcome.value);
          showToast('Rule ' + rule.id + ' rejected.', 'success');
          refreshNavCounts();
          await reloadView({ preserveScroll: true });
        } catch (error) {
          showErrorIn(feedback, error, 'Rejection failed.');
          setBusy(false);
        }
      });
    }
  }

  // ---------------------------------------------------------------------------
  // Ingress views
  // ---------------------------------------------------------------------------

  function errorRefHtml(ref) {
    var value = String(ref == null ? '' : ref);
    var match = /^([A-Z]{2,4}-[A-Z]{2,6}-\d{3})(\..+)?$/.exec(value);
    if (match) return '<a class="mono" href="#/rules/' + esc(encodeURIComponent(match[1])) + '">' + esc(value) + '</a>';
    return '<span class="mono">' + esc(value) + '</span>';
  }

  async function renderIngressList(seq) {
    var ingresses = await api('/api/ingresses');
    if (!isCurrent(seq)) return;
    var list = Array.isArray(ingresses) ? ingresses : [];
    var content = !list.length
      ? '<p class="empty-state">No ingress points in the repository.</p>'
      : '<div class="table-wrap"><table class="data-table">' +
          '<caption>' + esc(list.length) + ' ingress points</caption>' +
          '<thead><tr><th scope="col">Identifier</th><th scope="col">Domain</th><th scope="col">Kind</th>' +
          '<th scope="col">Operation</th><th scope="col">Actor</th></tr></thead>' +
          '<tbody>' + list.map(function (ing) {
            var href = '#/ingresses/' + encodeURIComponent(ing.id);
            return '<tr>' +
              '<td class="id-cell"><a href="' + esc(href) + '">' + esc(ing.id) + '</a></td>' +
              '<td><span class="chip">' + esc(ing.domain || '') + '</span></td>' +
              '<td>' + kindBadge(ing.kind) + '</td>' +
              '<td class="mono break"><a href="' + esc(href) + '" style="color:var(--text)">' + esc(ing.operation || '') + '</a></td>' +
              '<td>' + esc(ing.actor || '') + '</td>' +
            '</tr>';
          }).join('') + '</tbody></table></div>';

    app.innerHTML = pageHeaderHtml('Ingress', esc(list.length) + ' external entry points with authorization guards', refreshButtonHtml()) +
      '<section class="card">' + content + '</section>';
    bindRefreshButtons();
  }

  function linkListHtml(ids) {
    var list = Array.isArray(ids) ? ids : [];
    if (!list.length) return '<p class="empty-state">No linked documents.</p>';
    return '<div class="links-grid">' + list.map(function (id) {
      return '<div class="link-pill">' + documentLink(id) + '</div>';
    }).join('') + '</div>';
  }

  async function renderIngressDetail(route, seq) {
    var id = route.parts[1];
    var ing = await api('/api/ingresses/' + encodeURIComponent(id));
    if (!isCurrent(seq)) return;
    var rules = Array.isArray(ing.rules) ? ing.rules : [];
    var authorization = Array.isArray(ing.authorization) ? ing.authorization : [];
    var errors = Array.isArray(ing.errors) ? ing.errors : [];

    var errorsHtml = errors.length
      ? '<div class="links-grid">' + errors.map(function (err) {
          return '<div class="link-pill">' + errorRefHtml(err) + '</div>';
        }).join('') + '</div>'
      : '<p class="empty-state">No error references.</p>';

    var subtitle = '<span class="mono" style="font-weight:650">' + esc(ing.id) + '</span>' +
      '<span class="chip">' + esc(ing.domain || '') + '</span>' + kindBadge(ing.kind);

    app.innerHTML = breadcrumbWithQueueHtml('#/ingresses', 'Ingress', 'ingress', ing.id) +
      pageHeaderHtml(ing.operation || ing.id, subtitle, refreshButtonHtml()) +
      '<div class="detail-layout">' +
        '<div class="detail-main">' +
          '<section class="card"><h2>Authorization rules</h2>' + linkListHtml(authorization) + '</section>' +
          '<section class="card"><h2>Business rules</h2>' + linkListHtml(rules) + '</section>' +
          '<section class="card"><h2>Errors</h2>' + errorsHtml + '</section>' +
          '<section class="card">' +
            '<div class="card-header"><h2>Verification</h2><a class="small" href="#/verify">Full report &rarr;</a></div>' +
            verificationDocumentHtml(ing.verification) +
          '</section>' +
          commentsCardHtml(ing.id, ing.comments, null) +
        '</div>' +
        '<aside class="detail-rail">' +
          '<section class="rail-card">' +
            '<h3>Quick actions</h3>' +
            '<div class="rail-actions">' +
              '<button type="button" class="button button-quiet button-small button-block" id="ing-edit-yaml">Edit YAML in Files</button>' +
              '<button type="button" class="button button-quiet button-small button-block" id="ing-open-inbox">Open inbox question</button>' +
            '</div>' +
          '</section>' +
          '<section class="rail-card"><h3>Metadata</h3><dl class="kv">' +
            '<dt>Identifier</dt><dd class="mono">' + esc(ing.id) + '</dd>' +
            '<dt>Domain</dt><dd>' + esc(ing.domain || '') + '</dd>' +
            '<dt>Kind</dt><dd>' + esc(ing.kind || '') + '</dd>' +
            '<dt>Actor</dt><dd>' + esc(ing.actor || '') + '</dd>' +
            '<dt>Hash</dt><dd>' + hashChipHtml(ing.semantic_hash) + '</dd>' +
          '</dl></section>' +
        '</aside>' +
      '</div>';

    bindRefreshButtons();
    setupCommentsPanel(ing.id, null);
    document.getElementById('ing-edit-yaml').addEventListener('click', function () { openYamlForDocument(ing.id); });
    document.getElementById('ing-open-inbox').addEventListener('click', function () { openNewInboxModal(ing.id); });
  }

  // ---------------------------------------------------------------------------
  // Inbox list & detail views (WEB-INB-001)
  // ---------------------------------------------------------------------------

  function inboxTableHtml(items) {
    var list = Array.isArray(items) ? items : [];
    if (!list.length) return '<p class="empty-state">No inbox items match the current filters.</p>';
    var rows = list.map(function (item) {
      var href = '#/inbox/' + encodeURIComponent(item.id);
      return '<tr>' +
        '<td class="id-cell"><a href="' + esc(href) + '" data-inbox-id="' + esc(item.id) + '">' + esc(item.id) + '</a> ' + blockingBadge(item.blocking) + '</td>' +
        '<td><a href="' + esc(href) + '" data-inbox-id="' + esc(item.id) + '" style="color:var(--text)">' + esc(item.title || '') + '</a></td>' +
        '<td>' + kindBadge(item.kind) + '</td>' +
        '<td>' + inboxStatusBadge(item.status) + '</td>' +
        '<td><span class="chip">' + esc(item.assigned_to || '') + '</span></td>' +
        '<td class="small muted">' + esc(item.severity || '\u2014') + '</td>' +
      '</tr>';
    }).join('');
    return '<div class="table-wrap"><table class="data-table">' +
      '<caption>' + esc(list.length) + ' inbox items</caption>' +
      '<thead><tr><th scope="col">Identifier</th><th scope="col">Title</th><th scope="col">Kind</th>' +
      '<th scope="col">Status</th><th scope="col">Assigned</th><th scope="col">Severity</th></tr></thead>' +
      '<tbody>' + rows + '</tbody></table></div>';
  }

  async function renderInboxList(route, seq) {
    var statusValues = ['', 'open', 'answered', 'resolved', 'wontfix'];
    var assignedValues = ['', 'human', 'agent'];
    var blockingValues = ['', 'true', 'false'];

    var current = {
      status: statusValues.indexOf(route.query.get('status') || '') !== -1 ? (route.query.get('status') || '') : '',
      assigned: assignedValues.indexOf(route.query.get('assigned') || '') !== -1 ? (route.query.get('assigned') || '') : '',
      blocking: blockingValues.indexOf(route.query.get('blocking') || '') !== -1 ? (route.query.get('blocking') || '') : ''
    };

    var items = await api(withQuery('/api/inbox', current));
    if (!isCurrent(seq)) return;

    var statusLabels = { '': 'All', open: 'Open', answered: 'Answered', resolved: 'Resolved', wontfix: 'Wontfix' };

    app.innerHTML = pageHeaderHtml(
      'Inbox',
      'Questions, contradictions and change requests between humans and agents.',
      '<button type="button" class="button button-primary" id="inbox-new-btn">+ Open item</button>' + refreshButtonHtml()
    ) +
      '<section class="card">' +
        '<div class="toolbar-row">' +
          '<div class="pill-tabs" role="tablist" aria-label="Filter inbox by status">' +
            statusValues.map(function (v) {
              return '<button type="button" role="tab" class="pill-tab" data-inb-status="' + esc(v) + '" aria-selected="' + String(current.status === v) + '">' +
                esc(statusLabels[v]) + '</button>';
            }).join('') +
          '</div>' +
          '<div class="filter-bar" style="margin-bottom:0">' +
            '<div class="field field-compact"><select id="inbox-filter-assigned" aria-label="Assigned owner">' +
              optionsHtml(assignedValues, { '': 'All owners', human: 'Human', agent: 'Agent' }, current.assigned) +
            '</select></div>' +
            '<div class="field field-compact"><select id="inbox-filter-blocking" aria-label="Blocking filter">' +
              optionsHtml(blockingValues, { '': 'All items', true: 'Blocking only', false: 'Non-blocking' }, current.blocking) +
            '</select></div>' +
          '</div>' +
        '</div>' +
        '<div id="inbox-results">' + inboxTableHtml(items) + '</div>' +
      '</section>';

    bindRefreshButtons();
    bindInboxRowClicks(items);

    function bindInboxRowClicks(list) {
      var resultsEl = document.getElementById('inbox-results');
      if (!resultsEl) return;
      Array.prototype.forEach.call(resultsEl.querySelectorAll('[data-inbox-id]'), function (a) {
        a.addEventListener('click', function () {
          state.queue = makeQueue('inbox', 'Inbox', list || []);
        });
      });
    }

    async function refreshList() {
      writeHashQuery('/inbox', current);
      var resultsEl = document.getElementById('inbox-results');
      if (!resultsEl) return;
      resultsEl.innerHTML = '<p class="loading" role="status">Loading...</p>';
      try {
        var fresh = await api(withQuery('/api/inbox', current));
        if (!resultsEl.isConnected) return;
        resultsEl.innerHTML = inboxTableHtml(fresh);
        bindInboxRowClicks(fresh);
      } catch (error) {
        if (!resultsEl.isConnected) return;
        resultsEl.innerHTML = '<div id="inbox-list-error"></div>';
        showErrorIn(document.getElementById('inbox-list-error'), error, 'Could not load inbox items.');
      }
    }

    Array.prototype.forEach.call(app.querySelectorAll('[data-inb-status]'), function (btn) {
      btn.addEventListener('click', function () {
        current.status = btn.getAttribute('data-inb-status') || '';
        Array.prototype.forEach.call(app.querySelectorAll('[data-inb-status]'), function (b) {
          b.setAttribute('aria-selected', String(b === btn));
        });
        refreshList();
      });
    });

    document.getElementById('inbox-filter-assigned').addEventListener('change', function (e) {
      current.assigned = e.target.value; refreshList();
    });
    document.getElementById('inbox-filter-blocking').addEventListener('change', function (e) {
      current.blocking = e.target.value; refreshList();
    });
    document.getElementById('inbox-new-btn').addEventListener('click', function () { openNewInboxModal(''); });
  }

  function isClosedInbox(item) {
    return item && (item.status === 'resolved' || item.status === 'wontfix');
  }

  async function renderInboxDetail(route, seq) {
    var id = route.parts[1];
    var results = await Promise.all([
      api('/api/inbox/' + encodeURIComponent(id)),
      api(withQuery('/api/comments', { target: id })).then(function (comments) {
        return { ok: true, items: comments };
      }).catch(function (error) { return { ok: false, error: error }; })
    ]);
    if (!isCurrent(seq)) return;

    var item = results[0];
    var commentsResult = results[1];
    var closed = isClosedInbox(item);
    var disabledAttr = closed ? ' disabled' : '';

    var targets = Array.isArray(item.target) ? item.target : [];
    var evidence = Array.isArray(item.evidence) ? item.evidence : [];
    var options = Array.isArray(item.options) ? item.options : [];
    var thread = Array.isArray(item.thread) ? item.thread : [];

    var optionsHtmlBlock = !options.length ? '' :
      '<section class="card"><h2>Proposed options</h2>' +
      '<ul class="option-list">' + options.map(function (opt) {
        return '<li class="option-item' + (opt.recommended ? ' recommended' : '') + '">' +
          '<div class="entry-head">' +
            '<span><strong class="mono">Option ' + esc(opt.id || '') + '</strong> ' +
              (opt.recommended ? '<span class="badge badge-resolved">recommended</span>' : '') + '</span>' +
            (!closed ? '<button type="button" class="button button-small" data-choose-option="' + esc(opt.id || '') + '" data-option-text="' + esc(opt.text || '') + '">Choose option &rarr;</button>' : '') +
          '</div>' +
          '<p style="margin:0">' + esc(opt.text || '') + '</p>' +
          (opt.consequence ? '<span class="option-consequence">Consequence: ' + esc(opt.consequence) + '</span>' : '') +
        '</li>';
      }).join('') + '</ul></section>';

    var evidenceHtmlBlock = !evidence.length ? '' :
      '<section class="card"><h2>Evidence</h2><ul class="plain-list">' +
      evidence.map(function (entry) { return '<li class="entry">' + esc(entry) + '</li>'; }).join('') +
      '</ul></section>';

    var threadHtml = thread.length
      ? '<ol class="thread-list">' + thread.map(function (entry) {
          var byClass = String(entry.by || '').toLowerCase() === 'human' ? ' by-human' : ' by-agent';
          return '<li class="thread-entry' + byClass + '">' +
            '<p class="comment-meta"><strong>' + esc(entry.by) + '</strong> &middot; ' + esc(entry.at || '') + '</p>' +
            '<p class="pre-wrap" style="margin:0.25rem 0 0">' + esc(entry.text || '') + '</p>' +
          '</li>';
        }).join('') + '</ol>'
      : '<p class="empty-state">No thread entries yet.</p>';

    var resolutionHtml = !item.resolution ? '' :
      '<section class="card"><h2>Resolution</h2><dl class="kv">' +
        '<dt>Action</dt><dd><span class="chip">' + esc(item.resolution.action || '') + '</span></dd>' +
        '<dt>Reference</dt><dd>' + (item.resolution.ref ? documentLink(item.resolution.ref) : '<span class="muted">None</span>') + '</dd>' +
      '</dl></section>';

    var closedBanner = closed
      ? '<div class="banner banner-warning">This item is <strong>' + esc(item.status) + '</strong>. Reply, resolve and wontfix actions are disabled.</div>'
      : '';

    var actionOptions = [
      { value: '', label: 'Select an action' },
      { value: 'rule_updated', label: 'rule_updated' },
      { value: 'adr_updated', label: 'adr_updated' },
      { value: 'new_rule', label: 'new_rule' },
      { value: 'none', label: 'none' }
    ].map(function (o) { return '<option value="' + esc(o.value) + '">' + esc(o.label) + '</option>'; }).join('');

    var defaultRef = targets.length ? targets[0] : '';
    var subtitle = '<span class="mono" style="font-weight:650">' + esc(item.id) + '</span>' +
      kindBadge(item.kind) + ' ' + inboxStatusBadge(item.status) + ' ' + blockingBadge(item.blocking) +
      (item.severity ? ' ' + kindBadge('severity: ' + item.severity) : '');

    app.innerHTML = breadcrumbWithQueueHtml('#/inbox', 'Inbox', 'inbox', item.id) +
      pageHeaderHtml(item.title || item.id, subtitle, refreshButtonHtml()) +
      '<div class="detail-layout">' +
        '<div class="detail-main">' +
          closedBanner +
          optionsHtmlBlock +
          evidenceHtmlBlock +
          '<section class="card"><h2>Discussion thread <span class="badge badge-neutral">' + esc(thread.length) + '</span></h2>' + threadHtml + '</section>' +
          resolutionHtml +
          commentsCardHtml(item.id, commentsResult.ok ? commentsResult.items : null, commentsResult.ok ? null : commentsResult.error) +
        '</div>' +

        '<aside class="detail-rail">' +
          '<section class="rail-card rail-card--review">' +
            '<h2>Inbox actions</h2>' +
            '<div class="action-tabs" role="tablist" aria-label="Inbox action">' +
              '<button type="button" role="tab" class="action-tab" data-inb-tab="reply" aria-selected="true">Reply</button>' +
              '<button type="button" role="tab" class="action-tab" data-inb-tab="resolve" aria-selected="false">Resolve</button>' +
              '<button type="button" role="tab" class="action-tab" data-inb-tab="wontfix" aria-selected="false">Wontfix</button>' +
            '</div>' +

            '<form class="form" id="inbox-reply-form" data-inb-panel="reply" novalidate>' +
              '<p class="field-hint" style="margin:0">Moves an open item to answered.</p>' +
              '<div class="field"><label for="inbox-reply-text">Reply</label>' +
                '<textarea id="inbox-reply-text" rows="4" required placeholder="Answer the question or state your decision..."' + disabledAttr + '></textarea></div>' +
              '<div class="form-feedback" id="inbox-reply-feedback"></div>' +
              '<button type="submit" class="button button-primary button-block"' + disabledAttr + '>Send reply</button>' +
            '</form>' +

            '<form class="form" id="inbox-resolve-form" data-inb-panel="resolve" hidden novalidate>' +
              '<div class="field"><label for="inbox-resolve-action">Action</label>' +
                '<select id="inbox-resolve-action" required' + disabledAttr + '>' + actionOptions + '</select></div>' +
              '<div class="field"><label for="inbox-resolve-ref">Reference</label>' +
                '<input type="text" id="inbox-resolve-ref" value="' + esc(defaultRef) + '" placeholder="Document identifier"' + disabledAttr + '>' +
                '<span class="field-hint">Required unless action is "none".</span></div>' +
              '<div class="field"><label for="inbox-resolve-decision">Decision (optional)</label>' +
                '<textarea id="inbox-resolve-decision" rows="2"' + disabledAttr + '></textarea></div>' +
              '<div class="field"><label for="inbox-resolve-text">Note (optional)</label>' +
                '<textarea id="inbox-resolve-text" rows="2"' + disabledAttr + '></textarea></div>' +
              '<div class="form-feedback" id="inbox-resolve-feedback"></div>' +
              '<button type="submit" class="button button-brass button-block"' + disabledAttr + '>Resolve item</button>' +
            '</form>' +

            '<form class="form" id="inbox-wontfix-form" data-inb-panel="wontfix" hidden novalidate>' +
              '<div class="field"><label for="inbox-wontfix-text">Reason</label>' +
                '<textarea id="inbox-wontfix-text" rows="4" required placeholder="Explain why this item will not be fixed..."' + disabledAttr + '></textarea></div>' +
              '<div class="form-feedback" id="inbox-wontfix-feedback"></div>' +
              '<button type="submit" class="button button-danger button-block"' + disabledAttr + '>Mark wontfix</button>' +
            '</form>' +
          '</section>' +

          queueTocCardHtml('inbox', item.id) +

          '<section class="rail-card">' +
            '<h3>Targets</h3>' +
            (targets.length ? linkListHtml(targets) : '<p class="empty-state">No targets.</p>') +
          '</section>' +

          '<section class="rail-card">' +
            '<h3>Metadata</h3>' +
            '<dl class="kv">' +
              '<dt>Opened by</dt><dd>' + esc(item.opened_by || '') + '</dd>' +
              '<dt>Assigned</dt><dd>' + esc(item.assigned_to || '') + '</dd>' +
              '<dt>Blocking</dt><dd>' + (item.blocking ? 'Yes' : 'No') + '</dd>' +
              '<dt>Severity</dt><dd>' + esc(item.severity || '\u2014') + '</dd>' +
              '<dt>Decision</dt><dd class="pre-wrap">' + (item.decision ? esc(item.decision) : '<span class="muted">None</span>') + '</dd>' +
            '</dl>' +
            '<div style="margin-top:0.75rem"><button type="button" class="button button-quiet button-small button-block" id="inb-edit-yaml">Edit YAML in Files</button></div>' +
          '</section>' +
        '</aside>' +
      '</div>';

    bindRefreshButtons();
    setupCommentsPanel(item.id, commentsResult.ok ? null : commentsResult.error);
    bindInboxActions(item, closed);
    scrollCurrentTocItem();
    document.getElementById('inb-edit-yaml').addEventListener('click', function () { openYamlForDocument(item.id); });
  }

  function bindInboxActions(item, closed) {
    function switchTab(name) {
      Array.prototype.forEach.call(app.querySelectorAll('[data-inb-tab]'), function (btn) {
        btn.setAttribute('aria-selected', String(btn.getAttribute('data-inb-tab') === name));
      });
      Array.prototype.forEach.call(app.querySelectorAll('[data-inb-panel]'), function (panel) {
        panel.hidden = panel.getAttribute('data-inb-panel') !== name;
      });
    }

    Array.prototype.forEach.call(app.querySelectorAll('[data-inb-tab]'), function (btn) {
      btn.addEventListener('click', function () { switchTab(btn.getAttribute('data-inb-tab')); });
    });

    // Option quick-select fills Reply & Decision fields
    Array.prototype.forEach.call(app.querySelectorAll('[data-choose-option]'), function (btn) {
      btn.addEventListener('click', function () {
        var optId = btn.getAttribute('data-choose-option');
        var optText = btn.getAttribute('data-option-text');
        var replyArea = document.getElementById('inbox-reply-text');
        var decArea = document.getElementById('inbox-resolve-decision');
        var sentence = 'Use option ' + optId + ': ' + optText;
        if (replyArea) replyArea.value = sentence;
        if (decArea) decArea.value = optId;
        switchTab('reply');
        if (replyArea) replyArea.focus();
        showToast('Option ' + optId + ' prefilled in reply.', 'info');
      });
    });

    var replyForm = document.getElementById('inbox-reply-form');
    if (replyForm) {
      replyForm.addEventListener('submit', async function (event) {
        event.preventDefault();
        if (closed) return;
        var textarea = document.getElementById('inbox-reply-text');
        var feedback = document.getElementById('inbox-reply-feedback');
        var text = textarea ? textarea.value.trim() : '';
        if (!text) { showErrorIn(feedback, { message: 'Reply text is required.' }); if (textarea) textarea.focus(); return; }
        var button = replyForm.querySelector('button[type="submit"]');
        clearFeedback(feedback);
        if (button) button.disabled = true;
        try {
          await api('/api/inbox/' + encodeURIComponent(item.id) + '/reply', { method: 'POST', body: { text: text } });
          showToast('Reply stored. Inbox item is now answered.', 'success');
          refreshNavCounts();
          await reloadView({ preserveScroll: true });
        } catch (error) {
          showErrorIn(feedback, error, 'Could not send reply.');
          if (button) button.disabled = false;
        }
      });
    }

    var resolveForm = document.getElementById('inbox-resolve-form');
    if (resolveForm) {
      resolveForm.addEventListener('submit', async function (event) {
        event.preventDefault();
        if (closed) return;
        var actionSelect = document.getElementById('inbox-resolve-action');
        var refInput = document.getElementById('inbox-resolve-ref');
        var textArea = document.getElementById('inbox-resolve-text');
        var decisionArea = document.getElementById('inbox-resolve-decision');
        var feedback = document.getElementById('inbox-resolve-feedback');
        var action = actionSelect ? actionSelect.value : '';
        var ref = refInput ? refInput.value.trim() : '';
        clearFeedback(feedback);
        if (!action) { showErrorIn(feedback, { message: 'An action is required.' }); if (actionSelect) actionSelect.focus(); return; }
        if (action !== 'none' && !ref) { showErrorIn(feedback, { message: 'A reference is required when action is not none.' }); if (refInput) refInput.focus(); return; }
        var body = { action: action };
        if (ref) body.ref = ref;
        if (textArea && textArea.value.trim()) body.text = textArea.value.trim();
        if (decisionArea && decisionArea.value.trim()) body.decision = decisionArea.value.trim();
        var button = resolveForm.querySelector('button[type="submit"]');
        if (button) button.disabled = true;
        try {
          await api('/api/inbox/' + encodeURIComponent(item.id) + '/resolve', { method: 'POST', body: body });
          showToast('Inbox item resolved.', 'success');
          refreshNavCounts();
          await reloadView({ preserveScroll: true });
        } catch (error) {
          showErrorIn(feedback, error, 'Could not resolve item.');
          if (button) button.disabled = false;
        }
      });
    }

    var wontfixForm = document.getElementById('inbox-wontfix-form');
    if (wontfixForm) {
      wontfixForm.addEventListener('submit', async function (event) {
        event.preventDefault();
        if (closed) return;
        var textarea = document.getElementById('inbox-wontfix-text');
        var feedback = document.getElementById('inbox-wontfix-feedback');
        var reason = textarea ? textarea.value.trim() : '';
        if (!reason) { showErrorIn(feedback, { message: 'A reason is required.' }); if (textarea) textarea.focus(); return; }
        var button = wontfixForm.querySelector('button[type="submit"]');
        clearFeedback(feedback);
        if (button) button.disabled = true;
        try {
          await api('/api/inbox/' + encodeURIComponent(item.id) + '/wontfix', { method: 'POST', body: { text: reason } });
          showToast('Inbox item marked wontfix.', 'success');
          refreshNavCounts();
          await reloadView({ preserveScroll: true });
        } catch (error) {
          showErrorIn(feedback, error, 'Could not mark item wontfix.');
          if (button) button.disabled = false;
        }
      });
    }
  }

  // ---------------------------------------------------------------------------
  // Decisions list & detail views (WEB-ADR-001)
  // ---------------------------------------------------------------------------

  async function renderDecisionsList(route, seq) {
    var decisions = await api('/api/decisions');
    if (!isCurrent(seq)) return;
    var list = Array.isArray(decisions) ? decisions : [];

    var current = {
      status: ['', 'proposed', 'accepted', 'rejected', 'draft', 'superseded'].indexOf((route.query.get('status') || '').toLowerCase()) !== -1
        ? (route.query.get('status') || '').toLowerCase() : '',
      filter: route.query.get('filter') || ''
    };

    var counts = { all: list.length, proposed: 0, accepted: 0, rejected: 0, draft: 0 };
    list.forEach(function (d) {
      var st = String(d.status || '').toLowerCase();
      if (Object.prototype.hasOwnProperty.call(counts, st)) counts[st] += 1;
    });

    function filtered() {
      var q = current.filter.trim().toLowerCase();
      return list.filter(function (d) {
        if (current.status && String(d.status || '').toLowerCase() !== current.status) return false;
        if (q) {
          var hay = (String(d.id || '') + ' ' + String(d.title || '') + ' ' + String(d.kind || '')).toLowerCase();
          if (hay.indexOf(q) === -1) return false;
        }
        return true;
      });
    }

    function renderTable() {
      var items = filtered();
      var el = document.getElementById('decisions-results');
      if (!el) return;
      if (!items.length) {
        el.innerHTML = '<p class="empty-state">' + (list.length ? 'No decisions match the filters.' : 'No decision records yet.') + '</p>';
        return;
      }
      var rows = items.map(function (dec) {
        var href = '#/decisions/' + encodeURIComponent(dec.id);
        return '<tr>' +
          '<td class="id-cell"><a href="' + esc(href) + '" data-dec-id="' + esc(dec.id) + '">' + esc(dec.id) + '</a> ' + blockingBadge(dec.blocking) + '</td>' +
          '<td><span class="chip">' + esc(String(dec.kind || '').toUpperCase()) + '</span></td>' +
          '<td><a href="' + esc(href) + '" data-dec-id="' + esc(dec.id) + '" style="color:var(--text)">' + esc(dec.title || '') + '</a></td>' +
          '<td>' + decisionStatusBadge(dec) + '</td>' +
          '<td class="nowrap mono muted">r' + esc(dec.rev != null ? dec.rev : '') + '</td>' +
          '<td>' + freshBadge(dec.fresh) + '</td>' +
        '</tr>';
      }).join('');
      el.innerHTML = '<div class="table-wrap"><table class="data-table">' +
        '<caption>' + esc(items.length) + ' of ' + esc(list.length) + ' decision records</caption>' +
        '<thead><tr><th scope="col">Identifier</th><th scope="col">Kind</th><th scope="col">Title</th>' +
        '<th scope="col">Status</th><th scope="col">Rev</th><th scope="col">Freshness</th></tr></thead>' +
        '<tbody>' + rows + '</tbody></table></div>';

      Array.prototype.forEach.call(el.querySelectorAll('[data-dec-id]'), function (a) {
        a.addEventListener('click', function () {
          state.queue = makeQueue('decision', 'Decisions', items);
        });
      });
    }

    var tabs = [
      { key: '', label: 'All', count: counts.all },
      { key: 'proposed', label: 'Proposed', count: counts.proposed },
      { key: 'accepted', label: 'Accepted', count: counts.accepted },
      { key: 'rejected', label: 'Rejected', count: counts.rejected },
      { key: 'draft', label: 'Draft', count: counts.draft }
    ];

    app.innerHTML = pageHeaderHtml(
      'Decisions',
      'Architecture (ADR) and Technical (TDR) decision records.',
      '<button type="button" class="button button-primary" id="dec-new-btn">+ New decision</button>' + refreshButtonHtml()
    ) +
      '<section class="card">' +
        '<div class="toolbar-row">' +
          '<div class="pill-tabs" role="tablist" aria-label="Filter decisions by status">' +
            tabs.map(function (t) {
              return '<button type="button" role="tab" class="pill-tab" data-dec-status="' + esc(t.key) + '" aria-selected="' + String(current.status === t.key) + '">' +
                esc(t.label) + ' <span class="pill-count">' + esc(t.count) + '</span></button>';
            }).join('') +
          '</div>' +
          '<div class="field" style="max-width:240px;"><input type="search" id="dec-filter" value="' + esc(current.filter) + '" placeholder="Filter by ID or title..." aria-label="Search decisions"></div>' +
        '</div>' +
        '<div id="decisions-results"></div>' +
      '</section>';

    bindRefreshButtons();
    renderTable();

    function sync() {
      writeHashQuery('/decisions', { status: current.status, filter: current.filter.trim() });
      renderTable();
    }

    Array.prototype.forEach.call(app.querySelectorAll('[data-dec-status]'), function (btn) {
      btn.addEventListener('click', function () {
        current.status = btn.getAttribute('data-dec-status') || '';
        Array.prototype.forEach.call(app.querySelectorAll('[data-dec-status]'), function (b) {
          b.setAttribute('aria-selected', String(b === btn));
        });
        sync();
      });
    });

    document.getElementById('dec-filter').addEventListener('input', debounce(function (e) { current.filter = e.target.value; sync(); }, 120));
    document.getElementById('dec-new-btn').addEventListener('click', openNewDecisionModal);
  }

  function alternativesHtml(alternatives) {
    var list = Array.isArray(alternatives) ? alternatives : [];
    if (!list.length) return '<p class="empty-state">No alternatives documented.</p>';
    return '<ul class="entry-list">' + list.map(function (alt) {
      return '<li class="entry"><p class="entry-title">' + esc(alt.option || '') + '</p>' +
        '<p class="pre-wrap small muted" style="margin:0">' + esc(alt.reason || '') + '</p></li>';
    }).join('') + '</ul>';
  }

  async function renderDecisionDetail(route, seq) {
    var id = route.parts[1];
    var dec = await api('/api/decisions/' + encodeURIComponent(id));
    if (!isCurrent(seq)) return;
    var blocking = Array.isArray(dec.blocking) ? dec.blocking : [];
    var kindText = String(dec.kind || '').toUpperCase();
    var q = queueNeighbors('decision', dec.id);
    var ddiff = dec.review_diff || null;
    var hasDiff = !!ddiff;
    var ctxDiff = ddiff && ddiff.fields && ddiff.fields.context ? ddiff.fields.context : null;
    var decDiff = ddiff && ddiff.fields && ddiff.fields.decision ? ddiff.fields.decision : null;
    var consDiff = ddiff && ddiff.fields && ddiff.fields.consequences ? ddiff.fields.consequences : null;

    var subtitle = '<span class="mono" style="font-weight:650">' + esc(dec.id) + '</span>' +
      '<span class="chip">' + esc(kindText) + '</span>' +
      '<span class="mono small">rev ' + esc(dec.rev) + '</span>' +
      decisionStatusBadge(dec) + ' ' + freshBadge(dec.fresh) + ' ' + blockingBadge(blocking.length > 0);

    app.innerHTML = breadcrumbWithQueueHtml('#/decisions', 'Decisions', 'decision', dec.id) +
      pageHeaderHtml(dec.title || dec.id, subtitle, refreshButtonHtml()) +
      '<div class="detail-layout">' +
        '<div class="detail-main">' +
          blockingBannerHtml(blocking) +
          reviewDiffBannerHtml(ddiff) +
          '<section class="card' + (ctxDiff ? ' card--diff-modified' : (hasDiff ? ' diff-unchanged' : '')) + '"><h2>Context' + (ctxDiff ? ' ' + diffStatusBadge(ctxDiff.status) : '') + '</h2><p class="statement-prose">' + (ctxDiff ? inlineWordDiffHtml(ctxDiff.before, ctxDiff.after, null) : formatInlineCode(dec.context || '', null)) + '</p></section>' +
          '<section class="card' + (decDiff ? ' card--diff-modified' : (hasDiff ? ' diff-unchanged' : '')) + '"><h2>Decision' + (decDiff ? ' ' + diffStatusBadge(decDiff.status) : '') + '</h2><p class="statement-prose">' + (decDiff ? inlineWordDiffHtml(decDiff.before, decDiff.after, null) : formatInlineCode(dec.decision || '', null)) + '</p></section>' +
          '<section class="card' + (consDiff ? ' card--diff-modified' : (hasDiff ? ' diff-unchanged' : '')) + '"><h2>Consequences' + (consDiff ? ' ' + diffStatusBadge(consDiff.status) : '') + '</h2><p class="pre-wrap">' + (consDiff ? inlineWordDiffHtml(consDiff.before, consDiff.after, null) : formatInlineCode(dec.consequences || '', null)) + '</p></section>' +
          '<section class="card' + (hasDiff ? ' diff-unchanged' : '') + '"><h2>Alternatives</h2>' + alternativesHtml(dec.alternatives) + '</section>' +
          '<section class="card' + (hasDiff ? ' diff-unchanged' : '') + '"><h2>Links</h2>' + linksListHtml(dec.links) + '</section>' +
          commentsCardHtml(dec.id, dec.comments, null) +
        '</div>' +

        '<aside class="detail-rail">' +
          (function () {
            var isSuperseded = dec.status === 'superseded';
            var needsReview = !isSuperseded && !(dec.status === 'accepted' && dec.fresh);
            var reviewCard = needsReview
              ? '<section class="rail-card rail-card--review">' +
                  '<h2>Human review</h2>' +
                  '<p class="small muted" style="margin-bottom:0.75rem">Accepting seals the current semantic hash.</p>' +
                  '<div class="rail-actions">' +
                    (q && q.next
                      ? '<button type="button" class="button button-brass button-block" id="decision-accept-next">Accept &amp; Next &rarr;</button>'
                      : (q ? '<button type="button" class="button button-brass button-block" id="decision-accept-next">Accept &amp; Finish &#10003;</button>' : '')) +
                    '<div class="rail-actions-row">' +
                      '<button type="button" class="button button-primary" id="decision-accept-button">Accept</button>' +
                      '<button type="button" class="button button-danger" id="decision-reject-button">Reject</button>' +
                    '</div>' +
                  '</div>' +
                  '<div id="review-feedback" class="form-feedback" style="margin-top:0.65rem"></div>' +
                '</section>'
              : '';
            var quickCard = '<section class="rail-card">' +
              '<h3>Quick actions</h3>' +
              '<div class="rail-actions">' +
                '<button type="button" class="button button-quiet button-small button-block" id="dec-edit-yaml">Edit YAML in Files</button>' +
                '<button type="button" class="button button-quiet button-small button-block" id="dec-open-inbox">Open inbox question</button>' +
                (!needsReview && !isSuperseded
                  ? '<button type="button" class="button button-quiet button-small button-block" id="decision-reject-button">Reject / Reopen</button>'
                  : '') +
              '</div>' +
              (!needsReview && !isSuperseded ? '<div id="review-feedback" class="form-feedback" style="margin-top:0.5rem"></div>' : '') +
            '</section>';
            var tocHtml = queueTocCardHtml('decision', dec.id);
            return needsReview ? (reviewCard + quickCard + tocHtml) : (tocHtml + quickCard);
          }()) +

          '<section class="rail-card">' +
            '<h3>Metadata &amp; hashes</h3>' +
            '<dl class="kv">' +
              '<dt>Status</dt><dd>' + decisionStatusBadge(dec) + '</dd>' +
              '<dt>Date</dt><dd class="mono">' + esc(dec.date || '\u2014') + '</dd>' +
              '<dt>Revision</dt><dd class="mono">' + esc(dec.rev != null ? dec.rev : '') + '</dd>' +
              '<dt>Semantic</dt><dd>' + hashChipHtml(dec.semantic_hash) + '</dd>' +
              '<dt>Validated</dt><dd>' + hashChipHtml(dec.validated_hash, 'Not validated') + '</dd>' +
              '<dt>Freshness</dt><dd>' + freshBadge(dec.fresh) + '</dd>' +
              (dec.supersedes ? '<dt>Supersedes</dt><dd>' + documentLink(dec.supersedes) + '</dd>' : '') +
            '</dl>' +
          '</section>' +
        '</aside>' +
      '</div>';

    bindRefreshButtons();
    bindReviewDiffControls();
    setupCommentsPanel(dec.id, null);
    bindDecisionReviewActions(dec, q);
    scrollCurrentTocItem();
    document.getElementById('dec-edit-yaml').addEventListener('click', function () { openYamlForDocument(dec.id); });
    document.getElementById('dec-open-inbox').addEventListener('click', function () { openNewInboxModal(dec.id); });
  }

  function bindDecisionReviewActions(dec, queueInfo) {
    var acceptBtn = document.getElementById('decision-accept-button');
    var acceptNextBtn = document.getElementById('decision-accept-next');
    var rejectBtn = document.getElementById('decision-reject-button');
    var feedback = document.getElementById('review-feedback');

    function setBusy(busy) {
      if (acceptBtn) acceptBtn.disabled = busy;
      if (acceptNextBtn) acceptNextBtn.disabled = busy;
      if (rejectBtn) rejectBtn.disabled = busy;
    }

    async function doAccept(advance) {
      var isFinal = Boolean(advance && queueInfo && !queueInfo.next);
      var confirmed = await askConfirm({
        title: 'Accept decision ' + dec.id,
        message: 'Record human acceptance for ' + dec.id + '? The current semantic hash becomes the validated hash.',
        confirmText: isFinal ? 'Accept & Finish' : (advance ? 'Accept & Next' : 'Accept decision')
      });
      if (!confirmed) return;
      clearFeedback(feedback);
      setBusy(true);
      try {
        var outcome = await performReview(function (token) {
          return api('/api/decisions/' + encodeURIComponent(dec.id) + '/accept', { method: 'POST', body: {}, token: token });
        });
        if (outcome.cancelled) { setBusy(false); return; }
        if (outcome.value) updateQueueItemStatus('decision', outcome.value);
        showToast('Decision ' + dec.id + ' accepted.', 'success');
        refreshNavCounts();
        if (advance && queueInfo && queueInfo.next) {
          window.location.hash = '#/decisions/' + encodeURIComponent(queueInfo.next);
        } else if (queueInfo && !queueInfo.next) {
          var ids = (state.queue && Array.isArray(state.queue.ids)) ? state.queue.ids.slice() : [dec.id];
          renderReviewQueueComplete('decision', ids);
        } else {
          await reloadView({ preserveScroll: true });
        }
      } catch (error) {
        showErrorIn(feedback, error, 'Acceptance failed.');
        setBusy(false);
      }
    }

    if (acceptBtn) acceptBtn.addEventListener('click', function () { doAccept(false); });
    if (acceptNextBtn) acceptNextBtn.addEventListener('click', function () { doAccept(true); });

    if (rejectBtn) {
      rejectBtn.addEventListener('click', async function () {
        var reason = await askReason({
          title: 'Reject decision ' + dec.id,
          message: 'A rejection adds the reason as an open comment on the decision record.',
          confirmText: 'Reject decision',
          label: 'Rejection reason',
          danger: true
        });
        if (!reason) return;
        clearFeedback(feedback);
        setBusy(true);
        try {
          var outcome = await performReview(function (token) {
            return api('/api/decisions/' + encodeURIComponent(dec.id) + '/reject', {
              method: 'POST', body: { reason: reason }, token: token
            });
          });
          if (outcome.cancelled) { setBusy(false); return; }
          showToast('Decision ' + dec.id + ' rejected.', 'success');
          refreshNavCounts();
          await reloadView({ preserveScroll: true });
        } catch (error) {
          showErrorIn(feedback, error, 'Rejection failed.');
          setBusy(false);
        }
      });
    }
  }

  // ---------------------------------------------------------------------------
  // Files browser & YAML editor (WEB-FILE-001)
  // ---------------------------------------------------------------------------

  function directoryOf(path) {
    var idx = path.lastIndexOf('/');
    return idx === -1 ? '.' : path.slice(0, idx);
  }

  function baseName(path) {
    var idx = path.lastIndexOf('/');
    return idx === -1 ? path : path.slice(idx + 1);
  }

  function docRouteFromFilePath(path) {
    var name = baseName(path);
    if (!/\.yaml$/i.test(name)) return null;
    var stem = name.slice(0, -5);
    return documentRoute(stem);
  }

  function renderFileLinesHtml(content) {
    var lines = String(content == null ? '' : content).split('\n');
    return '<pre class="file-content" tabindex="0" aria-label="File content">' + lines.map(function (line, index) {
      return '<span class="file-line" id="L' + String(index + 1) + '">' + esc(line) + '</span>';
    }).join('') + '</pre>';
  }

  function selectEditorLine(editor, content, lineNumber) {
    var lines = String(content == null ? '' : content).split('\n');
    if (lineNumber < 1 || lineNumber > lines.length) return;
    var before = 0;
    for (var i = 0; i < lineNumber - 1; i += 1) before += lines[i].length + 1;
    var lineText = lines[lineNumber - 1] || '';
    var style = window.getComputedStyle(editor);
    var lineHeight = parseFloat(style.lineHeight) || (parseFloat(style.fontSize) || 14) * 1.5;
    editor.scrollTop = Math.max(0, (lineNumber - 1) * lineHeight - editor.clientHeight / 2);
    try { editor.focus(); editor.setSelectionRange(before, before + lineText.length); } catch (e) {}
  }

  function showFileConflict(container, filePath, onReloaded) {
    container.textContent = '';
    container.className = 'banner banner-error';
    container.setAttribute('role', 'alert');
    var p = document.createElement('p');
    p.textContent = 'Conflict: this file changed on disk since you loaded it. Your edits remain in the editor.';
    container.appendChild(p);
    var button = document.createElement('button');
    button.type = 'button';
    button.className = 'button button-small';
    button.textContent = 'Reload from disk';
    button.addEventListener('click', async function () {
      button.disabled = true;
      try {
        var reloaded = await api('/api/files/content?path=' + encodeURIComponent(filePath));
        onReloaded(reloaded || {});
      } catch (error) {
        showErrorIn(container, error, 'Could not reload file.');
      }
    });
    container.appendChild(button);
  }

  function bindFileEditor(filePath, initialEtag, initialContent) {
    var form = document.getElementById('file-edit-form');
    var editor = document.getElementById('file-editor');
    var feedback = document.getElementById('file-save-feedback');
    var conflictBox = document.getElementById('file-conflict');
    var etagEl = document.getElementById('file-etag');
    var dirtyBadge = document.getElementById('file-dirty-badge');
    if (!form || !editor) return;
    var currentEtag = initialEtag || '';
    var savedContent = initialContent;

    function updateDirty() {
      state.fileDirty = editor.value !== savedContent;
      if (dirtyBadge) dirtyBadge.hidden = !state.fileDirty;
    }

    editor.addEventListener('input', updateDirty);
    editor.addEventListener('keydown', function (event) {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 's') {
        event.preventDefault();
        form.requestSubmit ? form.requestSubmit() : form.dispatchEvent(new Event('submit', { cancelable: true }));
      }
    });

    form.addEventListener('submit', async function (event) {
      event.preventDefault();
      clearFeedback(feedback);
      if (conflictBox) { conflictBox.textContent = ''; conflictBox.className = ''; }
      var button = form.querySelector('button[type="submit"]');
      if (button) button.disabled = true;
      try {
        var saved = await api('/api/files', {
          method: 'PUT',
          body: { path: filePath, content: editor.value, etag: currentEtag }
        });
        currentEtag = saved && saved.etag ? saved.etag : currentEtag;
        if (etagEl) etagEl.textContent = currentEtag;
        if (saved && typeof saved.content === 'string') {
          editor.value = saved.content;
        }
        savedContent = editor.value;
        updateDirty();
        refreshNavCounts();
        showSuccessIn(feedback, 'File validated and saved.');
        showToast('Saved: ' + filePath, 'success');
      } catch (error) {
        if (error instanceof ApiError && error.status === 409) {
          if (conflictBox) {
            showFileConflict(conflictBox, filePath, function (reloaded) {
              currentEtag = reloaded.etag || '';
              editor.value = typeof reloaded.content === 'string' ? reloaded.content : '';
              savedContent = editor.value;
              updateDirty();
              if (etagEl) etagEl.textContent = currentEtag;
              clearFeedback(feedback);
              conflictBox.textContent = '';
              conflictBox.className = '';
              showSuccessIn(feedback, 'Reloaded from disk.');
            });
          }
        } else {
          showErrorIn(feedback, error, 'Could not save file.');
        }
      } finally {
        if (button) button.disabled = false;
      }
    });
  }

  async function loadFilePane(filePath, lineNumber, seq) {
    var pane = document.getElementById('file-pane');
    if (!pane) return;
    var target = 'file:' + filePath;

    var results = await Promise.all([
      api('/api/files/content?path=' + encodeURIComponent(filePath)).then(function (data) {
        return { ok: true, data: data };
      }).catch(function (error) { return { ok: false, error: error }; }),
      api(withQuery('/api/comments', { target: target })).then(function (comments) {
        return { ok: true, items: comments };
      }).catch(function (error) { return { ok: false, error: error }; })
    ]);
    if (!isCurrent(seq) || !pane.isConnected) return;
    var contentResult = results[0];
    var commentsResult = results[1];

    if (!contentResult.ok) {
      pane.innerHTML = '<div class="stack">' +
        '<section class="card"><h2>File error</h2><div id="file-load-error"></div></section>' +
        commentsCardHtml(target, commentsResult.ok ? commentsResult.items : null, commentsResult.ok ? null : commentsResult.error) +
        '</div>';
      showErrorIn(document.getElementById('file-load-error'), contentResult.error, 'Could not open file ' + filePath + '.');
      setupCommentsPanel(target, commentsResult.ok ? null : commentsResult.error);
      return;
    }

    var file = contentResult.data || {};
    var resolvedPath = file.path || filePath;
    var content = typeof file.content === 'string' ? file.content : '';
    var editable = !!file.editable;
    var kind = file.kind || '';
    var etag = file.etag || '';
    var docHref = docRouteFromFilePath(resolvedPath);

    var metaHtml = '<div class="editor-toolbar">' +
      '<div>' +
        '<h2 class="mono break" style="font-size:0.95rem; margin:0">' + esc(resolvedPath) + '</h2>' +
        '<p class="comment-meta" style="margin:0.2rem 0 0">' +
          (kind ? kindBadge(kind) + ' ' : '') +
          (editable ? '<span class="badge badge-ok">editable</span>' : '<span class="badge badge-neutral">read-only</span>') +
          ' <span class="badge badge-stale" id="file-dirty-badge" hidden>unsaved</span>' +
          ' <span class="mono">ETag: <span id="file-etag">' + esc(etag) + '</span></span>' +
        '</p>' +
      '</div>' +
      '<div class="form-actions">' +
        (docHref ? '<a class="button button-small" href="' + esc(docHref) + '">View document &rarr;</a>' : '') +
      '</div>' +
    '</div>';

    var bodyHtml = editable
      ? '<form class="form" id="file-edit-form" novalidate>' +
          metaHtml +
          '<div class="field">' +
            '<textarea id="file-editor" class="editor" spellcheck="false" aria-label="File content">' + esc(content) + '</textarea>' +
          '</div>' +
          '<div class="form-feedback" id="file-save-feedback"></div>' +
          '<div id="file-conflict"></div>' +
          '<div class="form-actions">' +
            '<button type="submit" class="button button-primary">Save file</button>' +
            '<span class="small muted"><kbd class="kbd">Ctrl+S</kbd> / <kbd class="kbd">⌘S</kbd> &middot; validates schema before writing</span>' +
          '</div>' +
        '</form>'
      : metaHtml + renderFileLinesHtml(content);

    pane.innerHTML = '<div class="stack">' +
      '<section class="card">' + bodyHtml + '</section>' +
      commentsCardHtml(target, commentsResult.ok ? commentsResult.items : null, commentsResult.ok ? null : commentsResult.error) +
      '</div>';

    setupCommentsPanel(target, commentsResult.ok ? null : commentsResult.error);

    if (editable) {
      bindFileEditor(resolvedPath, etag, content);
      if (lineNumber > 0) selectEditorLine(document.getElementById('file-editor'), content, lineNumber);
    } else if (lineNumber > 0) {
      var lineEl = document.getElementById('L' + String(lineNumber));
      if (lineEl) {
        lineEl.classList.add('highlight');
        try { lineEl.scrollIntoView({ block: 'center' }); } catch (e) { lineEl.scrollIntoView(); }
      }
    }
  }

  async function renderFiles(route, seq) {
    var filesResponse = await api('/api/files');
    if (!isCurrent(seq)) return;
    var files = filesResponse && Array.isArray(filesResponse.files) ? filesResponse.files : [];
    var selectedPath = route.query.get('path') || '';
    var lineNumber = parseInt(route.query.get('line') || '0', 10);
    if (!isFinite(lineNumber) || lineNumber < 0) lineNumber = 0;

    function renderTree(query) {
      var q = String(query || '').trim().toLowerCase();
      var groups = {};
      files.forEach(function (file) {
        if (!file || !file.path) return;
        if (q && file.path.toLowerCase().indexOf(q) === -1) return;
        var dir = directoryOf(file.path);
        if (!groups[dir]) groups[dir] = [];
        groups[dir].push(file);
      });
      var dirs = Object.keys(groups).sort();
      if (!dirs.length) return '<p class="empty-state">No matching files.</p>';
      return dirs.map(function (dir) {
        var items = groups[dir].slice().sort(function (a, b) { return a.path < b.path ? -1 : (a.path > b.path ? 1 : 0); });
        return '<section class="file-group">' +
          '<h3 class="file-group-title">' + esc(dir) + '</h3>' +
          '<ul class="file-list">' + items.map(function (file) {
            var active = file.path === selectedPath;
            return '<li><a class="file-link' + (active ? ' active' : '') + '" href="#/files?path=' + esc(encodeURIComponent(file.path)) + '"' +
              (active ? ' aria-current="page"' : '') + ' title="' + esc(file.path) + '">' +
              '<span class="break">' + esc(baseName(file.path)) + '</span>' +
              (file.kind ? '<span class="file-kind">' + esc(file.kind) + '</span>' : '') +
              '</a></li>';
          }).join('') + '</ul></section>';
      }).join('');
    }

    var paneHtml = selectedPath
      ? '<p class="loading" role="status">Loading file...</p>'
      : '<div class="card"><p class="empty-state">Select a YAML specification file on the left to inspect or edit it.</p></div>';

    app.innerHTML = pageHeaderHtml('Files', esc(files.length) + ' files in specification root', refreshButtonHtml()) +
      '<div class="files-layout">' +
        '<aside class="card file-tree" aria-label="Files">' +
          '<input type="search" id="file-tree-filter" class="file-tree-search" placeholder="Filter files..." aria-label="Filter files">' +
          '<div id="file-tree-list">' + renderTree('') + '</div>' +
        '</aside>' +
        '<div class="file-pane" id="file-pane">' + paneHtml + '</div>' +
      '</div>';

    bindRefreshButtons();
    document.getElementById('file-tree-filter').addEventListener('input', debounce(function (e) {
      document.getElementById('file-tree-list').innerHTML = renderTree(e.target.value);
    }, 120));

    if (selectedPath) await loadFilePane(selectedPath, lineNumber, seq);
  }

  // ---------------------------------------------------------------------------
  // Verification view (WEB-VERIFY-001)
  // ---------------------------------------------------------------------------

  function issueHtml(issue) {
    var location = issue.file ? fileLocationLink(issue.file, issue.line) : '<span class="muted">No file location</span>';
    var details = [];
    if (issue.document) details.push('Doc: ' + documentLink(issue.document));
    if (issue.unit) details.push('Unit: <span class="mono">' + esc(issue.unit) + '</span>');
    if (issue.tag_kind) details.push('Kind: <span class="chip">' + esc(issue.tag_kind) + '</span>');
    if (issue.target) details.push('Target: ' + documentLink(issue.target));
    var hashHtml = (issue.old_hash || issue.current_hash)
      ? '<p class="hash-pair" style="margin:0.25rem 0 0">' + esc(issue.old_hash || '\u2014') + ' &rarr; ' + esc(issue.current_hash || '\u2014') + '</p>'
      : '';
    return '<li class="issue-item">' +
      '<div class="issue-head">' + verifyStatusBadge(issue.kind) +
        (details.length ? '<span class="comment-meta">' + details.join(' &middot; ') + '</span>' : '') +
      '</div>' +
      '<p style="margin:0 0 0.25rem">' + esc(issue.message || '') + '</p>' +
      '<p class="comment-meta" style="margin:0">Location: ' + location + '</p>' +
      hashHtml +
    '</li>';
  }

  function verificationDocumentDetailsHtml(doc, autoOpen) {
    var route = documentRoute(doc.id);
    var openAttr = (autoOpen && !doc.ok) ? ' open' : '';
    var rowCount = Array.isArray(doc.rows) ? doc.rows.length : 0;
    return '<details class="doc-details"' + openAttr + '>' +
      '<summary>' +
        '<span style="display:inline-flex; align-items:center; gap:0.6rem; flex-wrap:wrap;">' +
          '<span class="mono">' + esc(doc.id) + '</span>' +
          '<span class="chip">' + esc(doc.kind || '') + '</span>' +
          verifyStatusBadge(doc.status) +
          (doc.ok ? '<span class="badge badge-ok">ok</span>' : '<span class="badge badge-stale">gaps</span>') +
        '</span>' +
        '<span class="small muted">' + esc(rowCount) + ' rows &middot; ' + (route ? '<a href="' + esc(route) + '">Open &rarr;</a>' : '') + '</span>' +
      '</summary>' +
      '<div class="doc-details-body">' +
        verificationRowsTableHtml(doc.rows, 'Verification rows for ' + doc.id) +
      '</div>' +
    '</details>';
  }

  async function renderVerify(seq) {
    var report = await api('/api/verify');
    if (!isCurrent(seq)) return;
    report = report || {};
    var overview = state.lastOverview;
    if (!overview && navCountsInFlight) {
      overview = await navCountsInFlight;
      if (!isCurrent(seq)) return;
    }
    var documents = Array.isArray(report.documents) ? report.documents : [];
    var issues = Array.isArray(report.issues) ? report.issues : [];
    updateGapCountFromReport(report);

    var rulesTotal = overview && overview.rules ? (overview.rules.total || 0) : 0;
    var rulesValidated = overview && overview.rules ? (overview.rules.validated || 0) : 0;
    var noValidatedRules = rulesTotal > 0 && rulesValidated === 0;
    var draftOnlyBanner = noValidatedRules
      ? '<section class="banner banner-warning" role="status">' +
          '<strong>0 of ' + esc(rulesTotal) + ' active rules are validated.</strong> ' +
          '<code>tropis verify</code> enforces missing-tag coverage only on validated rules. ' +
          'Open the <a href="#/report" style="color:inherit;text-decoration:underline;font-weight:650">Implementation report</a> to inspect <code>@implements</code> and unit coverage across all draft rules.' +
        '</section>'
      : '';

    var gapDocs = documents.filter(function (d) { return !d.ok; });
    var filterMode = gapDocs.length ? 'gaps' : 'all';
    var searchQuery = '';
    var PAGE_SIZE = 50;
    var docsLimit = PAGE_SIZE;
    var issuesLimit = PAGE_SIZE;

    function renderIssues() {
      var el = document.getElementById('verify-issues-body');
      if (!el) return;
      if (!issues.length) {
        el.innerHTML = '<p class="empty-state">No verification issues.</p>';
        return;
      }
      var visible = issues.slice(0, issuesLimit);
      var remaining = issues.length - visible.length;
      var pager = remaining > 0
        ? '<div class="form-actions" style="margin-top:0.75rem">' +
            '<button type="button" class="button button-small" id="verify-issues-more">Show ' + esc(Math.min(PAGE_SIZE, remaining)) + ' more (' + esc(remaining) + ' remaining)</button>' +
            '<button type="button" class="button button-small button-quiet" id="verify-issues-all">Show all ' + esc(issues.length) + '</button>' +
          '</div>'
        : '';
      el.innerHTML = '<ul class="issue-list">' + visible.map(issueHtml).join('') + '</ul>' + pager;
      var moreBtn = document.getElementById('verify-issues-more');
      if (moreBtn) moreBtn.addEventListener('click', function () { issuesLimit += PAGE_SIZE; renderIssues(); });
      var allBtn = document.getElementById('verify-issues-all');
      if (allBtn) allBtn.addEventListener('click', function () { issuesLimit = issues.length; renderIssues(); });
    }

    function renderDocs() {
      var q = searchQuery.trim().toLowerCase();
      var list = (filterMode === 'gaps' ? gapDocs : documents).filter(function (d) {
        if (!q) return true;
        return String(d.id || '').toLowerCase().indexOf(q) !== -1;
      });
      var el = document.getElementById('verify-docs');
      if (!el) return;
      if (!list.length) {
        el.innerHTML = '<div class="card"><p class="empty-state">No documents match the current filter.</p></div>';
        return;
      }
      var visible = list.slice(0, docsLimit);
      var autoOpen = visible.length <= 10;
      var remaining = list.length - visible.length;
      var pager = remaining > 0
        ? '<div class="card"><div class="form-actions">' +
            '<button type="button" class="button button-small" id="verify-docs-more">Show ' + esc(Math.min(PAGE_SIZE, remaining)) + ' more documents (' + esc(remaining) + ' remaining)</button>' +
            '<button type="button" class="button button-small button-quiet" id="verify-docs-all">Show all ' + esc(list.length) + '</button>' +
          '</div></div>'
        : '';
      el.innerHTML = visible.map(function (d) { return verificationDocumentDetailsHtml(d, autoOpen); }).join('') + pager;
      var moreBtn = document.getElementById('verify-docs-more');
      if (moreBtn) moreBtn.addEventListener('click', function () { docsLimit += PAGE_SIZE; renderDocs(); });
      var allBtn = document.getElementById('verify-docs-all');
      if (allBtn) allBtn.addEventListener('click', function () { docsLimit = list.length; renderDocs(); });
    }

    var statusCardClass = !report.ok ? ' stat-card--alert' : (noValidatedRules ? ' stat-card--warn' : ' stat-card--ok');
    var statusLabel = !report.ok ? 'Gaps' : (noValidatedRules ? 'Unvalidated' : 'Pass');

    app.innerHTML = pageHeaderHtml(
      'Verification',
      'Live coverage, freshness and orphan report recomputed from disk.',
      '<a class="button button-quiet" href="#/report">Implementation report</a>' + refreshButtonHtml()
    ) +
      '<div class="stack">' +
        draftOnlyBanner +
        '<section class="stats-grid">' +
          '<div class="stat-card' + statusCardClass + '">' +
            '<div class="stat-head"><span>Status</span></div>' +
            '<p class="stat-value">' + esc(statusLabel) + '</p>' +
            '<div class="stat-meta"><span>' + esc(documents.length) + ' documents (' + esc(rulesValidated) + ' validated rules)</span></div>' +
          '</div>' +
          '<div class="stat-card"><div class="stat-head"><span>Stale</span></div><p class="stat-value">' + esc(report.stale_count || 0) + '</p></div>' +
          '<div class="stat-card"><div class="stat-head"><span>Missing</span></div><p class="stat-value">' + esc(report.missing_count || 0) + '</p></div>' +
          '<div class="stat-card"><div class="stat-head"><span>Unknown</span></div><p class="stat-value">' + esc(report.unknown_count || 0) + '</p></div>' +
          '<div class="stat-card"><div class="stat-head"><span>Orphans</span></div><p class="stat-value">' + esc(report.orphan_count || 0) + '</p></div>' +
          '<div class="stat-card"><div class="stat-head"><span>Malformed</span></div><p class="stat-value">' + esc(report.malformed_count || 0) + '</p></div>' +
        '</section>' +

        (issues.length ? '<section class="card"><h2>Issues <span class="badge badge-missing">' + esc(issues.length) + '</span></h2><div id="verify-issues-body"></div></section>' : '') +

        '<section class="card">' +
          '<div class="toolbar-row" style="margin-bottom:0">' +
            '<div class="pill-tabs" role="tablist" aria-label="Filter verification documents">' +
              '<button type="button" role="tab" class="pill-tab" data-ver-mode="gaps" aria-selected="' + String(filterMode === 'gaps') + '">Gaps only <span class="pill-count">' + esc(gapDocs.length) + '</span></button>' +
              '<button type="button" role="tab" class="pill-tab" data-ver-mode="all" aria-selected="' + String(filterMode === 'all') + '">All documents <span class="pill-count">' + esc(documents.length) + '</span></button>' +
            '</div>' +
            '<div class="field" style="max-width:240px;"><input type="search" id="verify-search" placeholder="Filter by document ID..." aria-label="Filter documents"></div>' +
          '</div>' +
        '</section>' +
        '<div id="verify-docs" class="stack"></div>' +
      '</div>';

    bindRefreshButtons();
    if (issues.length) renderIssues();
    renderDocs();

    Array.prototype.forEach.call(app.querySelectorAll('[data-ver-mode]'), function (btn) {
      btn.addEventListener('click', function () {
        filterMode = btn.getAttribute('data-ver-mode');
        docsLimit = PAGE_SIZE;
        Array.prototype.forEach.call(app.querySelectorAll('[data-ver-mode]'), function (b) {
          b.setAttribute('aria-selected', String(b === btn));
        });
        renderDocs();
      });
    });
    document.getElementById('verify-search').addEventListener('input', debounce(function (e) {
      searchQuery = e.target.value;
      docsLimit = PAGE_SIZE;
      renderDocs();
    }, 150));
  }

  // ---------------------------------------------------------------------------
  // Domains list & detail views (with interactive Mermaid graphs)
  // ---------------------------------------------------------------------------

  async function renderDomainsList(seq) {
    var domains = await api('/api/domains');
    if (!isCurrent(seq)) return;
    var list = Array.isArray(domains) ? domains : [];
    var direction = 'LR';

    var cardsHtml = !list.length
      ? '<div class="card"><p class="empty-state">No bounded domains defined in this repository.</p></div>'
      : '<div class="domains-grid">' + list.map(function (d) {
          var total = Number(d.rules_total) || 0;
          var val = Number(d.rules_validated) || 0;
          var pct = total > 0 ? Math.round((val / total) * 100) : 0;
          var href = '#/domains/' + encodeURIComponent(d.domain);
          var depsHtml = (d.depends_on && d.depends_on.length)
            ? '<div class="domain-deps"><span class="muted">Depends on:</span> ' +
              d.depends_on.map(function (dep) {
                return '<a class="chip" href="#/domains/' + esc(encodeURIComponent(dep)) + '">' + esc(dep) + '</a>';
              }).join(' ') + '</div>'
            : '<div class="domain-deps"><span class="muted">Root domain (no dependencies)</span></div>';
          var usedByHtml = (d.depended_by && d.depended_by.length)
            ? '<div class="domain-deps"><span class="muted">Used by:</span> ' +
              d.depended_by.map(function (dep) {
                return '<a class="chip" href="#/domains/' + esc(encodeURIComponent(dep)) + '">' + esc(dep) + '</a>';
              }).join(' ') + '</div>'
            : '';
          return '<article class="domain-card">' +
            '<div class="domain-card-head">' +
              '<div>' +
                '<h3 style="margin:0"><a href="' + esc(href) + '" style="color:var(--text)">' + esc(d.title || d.domain) + '</a></h3>' +
                '<span class="mono small muted">' + esc(d.domain) + '</span>' +
              '</div>' +
              '<span class="domain-prefix">' + esc(d.prefix || d.domain.toUpperCase()) + '</span>' +
            '</div>' +
            '<p class="small" style="color:var(--text-2); margin:0">' + esc(d.description || 'No description.') + '</p>' +
            '<div>' +
              '<div class="progress progress-sm"><div class="progress-bar" style="width:' + esc(pct) + '%"></div></div>' +
              '<div class="progress-label"><span>' + esc(val) + ' / ' + esc(total) + ' validated</span><span>' + esc(pct) + '%</span></div>' +
            '</div>' +
            depsHtml + usedByHtml +
            '<div class="domain-metrics">' +
              '<span><strong>' + esc(total) + '</strong> rules (' + esc(d.rules_draft || 0) + ' draft' + ((d.rules_extracted || 0) > 0 ? ', ' + esc(d.rules_extracted) + ' extracted' : '') + ')</span>' +
              '<span><strong>' + esc(d.glossary_count || 0) + '</strong> terms</span>' +
              '<span><strong>' + esc(d.ingress_count || 0) + '</strong> ingress</span>' +
              '<a href="' + esc(href) + '" style="margin-left:auto; font-weight:600">Inspect &rarr;</a>' +
            '</div>' +
          '</article>';
        }).join('') + '</div>';

    var dirControls = '<div class="pill-tabs" role="tablist" aria-label="Graph direction">' +
      '<button type="button" role="tab" class="pill-tab" data-dom-dir="LR" aria-selected="true">Horizontal</button>' +
      '<button type="button" role="tab" class="pill-tab" data-dom-dir="TD" aria-selected="false">Vertical</button>' +
      '</div>';

    app.innerHTML = pageHeaderHtml(
      'Domains',
      esc(list.length) + ' bounded contexts &middot; click any node or card to explore rules, glossary and links',
      refreshButtonHtml()
    ) +
      '<div class="stack">' +
        (list.length ? '<section class="card">' + mermaidWidgetHtml('domains-arch', 'Domain dependency graph', dirControls) + '</section>' : '') +
        cardsHtml +
      '</div>';

    bindRefreshButtons();

    function drawGraph() {
      if (!list.length) return;
      var g = buildDomainsMermaid(list, direction, null);
      renderMermaidBox('domains-arch', g.code, { nodeRoutes: g.nodeRoutes });
    }
    drawGraph();

    Array.prototype.forEach.call(app.querySelectorAll('[data-dom-dir]'), function (btn) {
      btn.addEventListener('click', function () {
        direction = btn.getAttribute('data-dom-dir') || 'LR';
        Array.prototype.forEach.call(app.querySelectorAll('[data-dom-dir]'), function (b) {
          b.setAttribute('aria-selected', String(b === btn));
        });
        drawGraph();
      });
    });
  }

  function buildDomainRulesMermaid(detail) {
    var dark = isDarkModeActive();
    var lines = ['flowchart LR'];
    var nodeRoutes = {};
    if (dark) {
      lines.push('  classDef validated fill:#113224,stroke:#34d399,color:#ecfdf5,stroke-width:2px');
      lines.push('  classDef draft fill:#2f2410,stroke:#e2b466,color:#fef3c7,stroke-width:1.5px');
      lines.push('  classDef ext fill:#101a2b,stroke:#93a7be,color:#cbd5e1,stroke-dasharray: 4 3');
    } else {
      lines.push('  classDef validated fill:#dcfce7,stroke:#15803d,color:#0b192c,stroke-width:2px');
      lines.push('  classDef draft fill:#fef3c7,stroke:#c8923b,color:#0b192c,stroke-width:1.5px');
      lines.push('  classDef ext fill:#f8fafc,stroke:#64748b,color:#334155,stroke-dasharray: 4 3');
    }
    var localSet = {};
    (detail.rules || []).forEach(function (r) {
      localSet[r.id] = true;
      var nid = mId('rule', r.id);
      var cls = (String(r.status || '').toLowerCase() === 'validated' && r.fresh) ? 'validated' : 'draft';
      var shortTitle = String(r.title || '').length > 32 ? String(r.title).slice(0, 30) + '...' : (r.title || '');
      lines.push('  ' + nid + '["' + mLabel(r.id) + '\\n' + mLabel(shortTitle) + '"]:::' + cls);
      nodeRoutes[nid] = '#/rules/' + encodeURIComponent(r.id);
    });
    var externalSeen = {};
    (detail.rule_links || []).forEach(function (l) {
      var fromId = mId('rule', l.from);
      var toId = localSet[l.to] ? mId('rule', l.to) : mId('ext', l.to);
      if (!localSet[l.to] && !externalSeen[l.to]) {
        externalSeen[l.to] = true;
        lines.push('  ' + toId + '["' + mLabel(l.to) + '"]:::ext');
        var rt = documentRoute(l.to);
        if (rt) nodeRoutes[toId] = rt;
      }
      var arrow = l.type === 'depends_on' ? ' ==>|' : ' -->|';
      lines.push('  ' + fromId + arrow + '"' + mLabel(l.type || 'relates_to') + '"| ' + toId);
    });
    return { code: lines.join('\n'), nodeRoutes: nodeRoutes };
  }

  function buildDomainIngressMermaid(detail) {
    var dark = isDarkModeActive();
    var lines = ['flowchart LR'];
    var nodeRoutes = {};
    if (dark) {
      lines.push('  classDef ing fill:#162438,stroke:#7cb0e8,color:#f1f5f9,stroke-width:2px');
      lines.push('  classDef auth fill:#2f2410,stroke:#e2b466,color:#fef3c7,stroke-width:2px');
      lines.push('  classDef rule fill:#101a2b,stroke:#93a7be,color:#e2e8f0,stroke-width:1.5px');
    } else {
      lines.push('  classDef ing fill:#e8eff7,stroke:#1e3a5f,color:#0b192c,stroke-width:2px');
      lines.push('  classDef auth fill:#fef3c7,stroke:#c8923b,color:#0b192c,stroke-width:2px');
      lines.push('  classDef rule fill:#ffffff,stroke:#526d85,color:#0b192c,stroke-width:1.5px');
    }
    var ingresses = detail.ingresses || [];
    if (!ingresses.length) {
      lines.push('  empty["No ingress points in this domain"]');
      return { code: lines.join('\n'), nodeRoutes: nodeRoutes };
    }
    var seenRules = {};
    ingresses.forEach(function (ing) {
      var iid = mId('ing', ing.id);
      var op = String(ing.operation || '').length > 28 ? String(ing.operation).slice(0, 26) + '...' : (ing.operation || '');
      lines.push('  ' + iid + '(["' + mLabel(ing.id) + '\\n' + mLabel(op) + '"]):::ing');
      nodeRoutes[iid] = '#/ingresses/' + encodeURIComponent(ing.id);
      var authMap = {};
      (ing.authorization || []).forEach(function (a) { authMap[a] = true; });
      (ing.rules || []).forEach(function (rid) {
        var rNode = mId('r', rid);
        if (!seenRules[rid]) {
          seenRules[rid] = true;
          lines.push('  ' + rNode + '["' + mLabel(rid) + '"]:::' + (authMap[rid] ? 'auth' : 'rule'));
          var rt = documentRoute(rid);
          if (rt) nodeRoutes[rNode] = rt;
        }
        if (authMap[rid]) lines.push('  ' + iid + ' ==>|"auth"| ' + rNode);
        else lines.push('  ' + iid + ' --> ' + rNode);
      });
    });
    return { code: lines.join('\n'), nodeRoutes: nodeRoutes };
  }

  function buildDomainContextMermaid(detail) {
    var dark = isDarkModeActive();
    var lines = ['flowchart LR'];
    var nodeRoutes = {};
    if (dark) {
      lines.push('  classDef self fill:#2f2410,stroke:#e2b466,color:#fef3c7,stroke-width:2.5px');
      lines.push('  classDef peer fill:#162438,stroke:#7cb0e8,color:#f1f5f9,stroke-width:1.5px');
    } else {
      lines.push('  classDef self fill:#fef3c7,stroke:#c8923b,color:#0b192c,stroke-width:2.5px');
      lines.push('  classDef peer fill:#eef3f9,stroke:#1e3a5f,color:#0b192c,stroke-width:1.5px');
    }
    var selfId = mId('ctx', detail.domain);
    lines.push('  ' + selfId + '["' + mLabel((detail.prefix ? detail.prefix + ' · ' : '') + detail.domain) + '"]:::self');
    (detail.depended_by || []).forEach(function (caller) {
      var cid = mId('ctx', caller);
      lines.push('  ' + cid + '["' + mLabel(caller) + '"]:::peer');
      lines.push('  ' + cid + ' -->|"depends_on"| ' + selfId);
      nodeRoutes[cid] = '#/domains/' + encodeURIComponent(caller);
    });
    (detail.depends_on || []).forEach(function (dep) {
      var did = mId('ctx', dep);
      lines.push('  ' + did + '["' + mLabel(dep) + '"]:::peer');
      lines.push('  ' + selfId + ' -->|"depends_on"| ' + did);
      nodeRoutes[did] = '#/domains/' + encodeURIComponent(dep);
    });
    return { code: lines.join('\n'), nodeRoutes: nodeRoutes };
  }

  async function renderDomainDetail(route, seq) {
    var name = route.parts[1];
    var detail = await api('/api/domains/' + encodeURIComponent(name));
    if (!isCurrent(seq)) return;

    var rules = Array.isArray(detail.rules) ? detail.rules : [];
    var ingresses = Array.isArray(detail.ingresses) ? detail.ingresses : [];
    var glossary = Array.isArray(detail.glossary) ? detail.glossary : [];
    var graphMode = 'rules';

    var graphTabs = '<div class="pill-tabs" role="tablist" aria-label="Domain graph mode">' +
      '<button type="button" role="tab" class="pill-tab" data-dg-mode="rules" aria-selected="true">Rules &amp; Links</button>' +
      '<button type="button" role="tab" class="pill-tab" data-dg-mode="ingress" aria-selected="false">Ingress &rarr; Rules</button>' +
      '<button type="button" role="tab" class="pill-tab" data-dg-mode="context" aria-selected="false">Domain Context</button>' +
      '</div>';

    var rulesTable = !rules.length
      ? '<p class="empty-state">No rules in this domain.</p>'
      : '<div class="table-wrap"><table class="data-table">' +
          '<thead><tr><th scope="col">Identifier</th><th scope="col">Title</th><th scope="col">Status</th><th scope="col">Rev</th></tr></thead>' +
          '<tbody>' + rules.map(function (r) {
            var href = '#/rules/' + encodeURIComponent(r.id);
            return '<tr>' +
              '<td class="id-cell"><a href="' + esc(href) + '" data-dom-rule="' + esc(r.id) + '">' + esc(r.id) + '</a> ' + blockingBadge(r.blocking) + '</td>' +
              '<td><a href="' + esc(href) + '" data-dom-rule="' + esc(r.id) + '" style="color:var(--text)">' + esc(r.title || '') + '</a></td>' +
              '<td>' + ruleStatusBadge(r) + '</td>' +
              '<td class="mono muted">r' + esc(r.rev || 1) + '</td>' +
            '</tr>';
          }).join('') + '</tbody></table></div>';

    var ingressTable = !ingresses.length
      ? '<p class="empty-state">No ingress points in this domain.</p>'
      : '<div class="table-wrap"><table class="data-table">' +
          '<thead><tr><th scope="col">Identifier</th><th scope="col">Kind</th><th scope="col">Operation</th><th scope="col">Actor</th></tr></thead>' +
          '<tbody>' + ingresses.map(function (ing) {
            var href = '#/ingresses/' + encodeURIComponent(ing.id);
            return '<tr>' +
              '<td class="id-cell"><a href="' + esc(href) + '">' + esc(ing.id) + '</a></td>' +
              '<td>' + kindBadge(ing.kind) + '</td>' +
              '<td class="mono break"><a href="' + esc(href) + '" style="color:var(--text)">' + esc(ing.operation || '') + '</a></td>' +
              '<td>' + esc(ing.actor || '') + '</td>' +
            '</tr>';
          }).join('') + '</tbody></table></div>';

    function renderGlossaryList(query) {
      var q = String(query || '').trim().toLowerCase();
      var filtered = glossary.filter(function (t) {
        if (!q) return true;
        return (String(t.term || '') + ' ' + String(t.definition || '') + ' ' + (t.not || []).join(' ')).toLowerCase().indexOf(q) !== -1;
      });
      if (!filtered.length) return '<p class="empty-state">No matching glossary terms.</p>';
      return '<dl class="def-list">' + filtered.map(function (t) {
        var excl = (t.not && t.not.length)
          ? '<span class="term-exclusion"><strong>Not:</strong> ' + esc(t.not.join(', ')) + '</span>'
          : '';
        return '<div><dt>' + esc(t.term) + '</dt><dd>' + esc(t.definition || '') + excl + '</dd></div>';
      }).join('') + '</dl>';
    }

    var subtitle = '<span class="domain-prefix">' + esc(detail.prefix || detail.domain.toUpperCase()) + '</span>' +
      '<span class="mono small">' + esc(detail.domain) + '</span>' +
      '<span>' + esc(rules.length) + ' rules &middot; ' + esc(glossary.length) + ' terms &middot; ' + esc(ingresses.length) + ' ingress</span>';

    var actions = '<a class="button button-small button-quiet" href="#/rules?domain=' + esc(encodeURIComponent(detail.domain)) + '">Filter in Rules</a>' +
      '<a class="button button-small button-quiet" href="#/report?domain=' + esc(encodeURIComponent(detail.domain)) + '">Implementation report</a>' +
      refreshButtonHtml();

    app.innerHTML = breadcrumbWithQueueHtml('#/domains', 'Domains', 'domain', detail.domain) +
      pageHeaderHtml(detail.title || detail.domain, subtitle, actions) +
      '<div class="stack">' +
        (detail.description ? '<section class="card"><p class="statement-prose" style="margin:0">' + esc(detail.description) + '</p></section>' : '') +
        '<section class="card">' + mermaidWidgetHtml('domain-graph', 'Structured domain graph (click any node)', graphTabs) + '</section>' +
        '<section class="card">' +
          '<div class="card-header"><h2>Domain glossary <span class="badge badge-neutral">' + esc(glossary.length) + '</span></h2>' +
            '<div class="field" style="max-width:240px;"><input type="search" id="glossary-search" placeholder="Search terms..." aria-label="Search glossary"></div></div>' +
          '<div id="domain-glossary-list">' + renderGlossaryList('') + '</div>' +
        '</section>' +
        '<section class="card">' +
          '<div class="card-header"><h2>Rules <span class="badge badge-neutral">' + esc(rules.length) + '</span></h2></div>' +
          rulesTable +
        '</section>' +
        '<section class="card">' +
          '<div class="card-header"><h2>Ingress points <span class="badge badge-neutral">' + esc(ingresses.length) + '</span></h2></div>' +
          ingressTable +
        '</section>' +
      '</div>';

    bindRefreshButtons();

    function drawDomainGraph() {
      var res = graphMode === 'ingress' ? buildDomainIngressMermaid(detail)
        : (graphMode === 'context' ? buildDomainContextMermaid(detail) : buildDomainRulesMermaid(detail));
      renderMermaidBox('domain-graph', res.code, { nodeRoutes: res.nodeRoutes });
    }
    drawDomainGraph();

    Array.prototype.forEach.call(app.querySelectorAll('[data-dg-mode]'), function (btn) {
      btn.addEventListener('click', function () {
        graphMode = btn.getAttribute('data-dg-mode') || 'rules';
        Array.prototype.forEach.call(app.querySelectorAll('[data-dg-mode]'), function (b) {
          b.setAttribute('aria-selected', String(b === btn));
        });
        drawDomainGraph();
      });
    });

    document.getElementById('glossary-search').addEventListener('input', debounce(function (e) {
      document.getElementById('domain-glossary-list').innerHTML = renderGlossaryList(e.target.value);
    }, 120));

    Array.prototype.forEach.call(app.querySelectorAll('[data-dom-rule]'), function (a) {
      a.addEventListener('click', function () {
        state.queue = makeQueue('rule', 'Domain: ' + detail.domain, rules);
      });
    });
  }

  // ---------------------------------------------------------------------------
  // Implementation Status Report view (#/report)
  // ---------------------------------------------------------------------------

  function classifyTag(tag) {
    if (!tag) return 'missing';
    if (String(tag.status || '').toUpperCase() === 'STALE') return 'outdated';
    if (!tag.hash || !String(tag.hash).trim()) return 'unpinned';
    return 'ok';
  }

  function tagUsageRowHtml(tag, targetId, expectedHash, showKind) {
    var st = classifyTag(tag);
    var cur = (tag && tag.current_hash) || expectedHash || '';
    var badgeHtml = '';
    var detailHtml = '';
    var actionHtml = '';

    if (st === 'outdated') {
      badgeHtml = '<span class="badge badge-stale" title="Pinned hash differs from current semantic hash">OUTDATED</span>';
      detailHtml = '<span class="hash-diff"><del>#' + esc(tag.hash || '') + '</del>&rarr;<strong>#' + esc(cur) + '</strong></span>';
      if (targetId && tag.file) {
        var ackCmd = 'tropis ack ' + targetId + ' --file ' + tag.file;
        actionHtml = '<button type="button" class="tag-copy-btn" data-copy="' + esc(ackCmd) + '" title="Copy tropis ack command">Copy ack</button>';
      }
    } else if (st === 'unpinned') {
      badgeHtml = '<span class="badge badge-unpinned" title="Tag has no #hash pin">NOT PINNED</span>';
      detailHtml = cur
        ? '<span class="small muted">no hash (current <code class="mono">#' + esc(cur) + '</code>)</span>'
        : '<span class="small muted">no hash pin</span>';
      if (targetId && cur) {
        var pinnedSnippet = '// @' + (tag.kind || 'implements') + '(' + targetId + '#' + cur + ')';
        actionHtml = '<button type="button" class="tag-copy-btn" data-copy="' + esc(pinnedSnippet) + '" title="Copy pinned tag with current hash">Pin #' + esc(cur) + '</button>';
      }
    } else {
      badgeHtml = '<span class="badge badge-ok" title="Pinned to current semantic hash">PINNED &middot; OK</span>';
      detailHtml = tag.hash ? '<span class="mono small muted">#' + esc(tag.hash) + '</span>' : '';
    }

    var kindHtml = showKind ? '<span class="chip">@' + esc(tag.kind || '') + '</span>' : '';
    return '<span class="tag-usage-item">' +
      badgeHtml +
      kindHtml +
      fileLocationLink(tag.file, tag.line) +
      detailHtml +
      actionHtml +
    '</span>';
  }

  function analyzeRuleImplementation(rule) {
    if (!rule.traceable) {
      return {
        implState: 'not_traceable',
        unitsTotal: 0,
        unitsOk: 0,
        unitsOutdated: 0,
        unitsUnpinned: 0,
        unitsMissing: 0,
        outdatedCount: 0,
        unpinnedCount: 0
      };
    }
    var implTags = (rule.tags || []).filter(function (t) { return t.kind === 'implements'; });
    var implOutdated = implTags.some(function (t) { return classifyTag(t) === 'outdated'; });
    var implUnpinned = implTags.some(function (t) { return classifyTag(t) === 'unpinned'; });
    var implOk = implTags.some(function (t) { return classifyTag(t) === 'ok'; });
    var implState = implOutdated ? 'outdated' : (implUnpinned ? 'unpinned' : (implOk ? 'ok' : 'missing'));

    var unitsTotal = 0;
    var unitsOk = 0;
    var unitsOutdated = 0;
    var unitsUnpinned = 0;
    var unitsMissing = 0;
    var outdatedCount = implTags.filter(function (t) { return classifyTag(t) === 'outdated'; }).length;
    var unpinnedCount = implTags.filter(function (t) { return classifyTag(t) === 'unpinned'; }).length;

    (rule.units || []).forEach(function (u) {
      var tags = u.tags || [];
      var uOutdated = tags.filter(function (t) { return classifyTag(t) === 'outdated'; }).length;
      var uUnpinned = tags.filter(function (t) { return classifyTag(t) === 'unpinned'; }).length;
      var hasOk = tags.some(function (t) { return classifyTag(t) === 'ok'; });
      var requiresVerify = Array.isArray(u.verify) && u.verify.length > 0;
      outdatedCount += uOutdated;
      unpinnedCount += uUnpinned;
      if (!requiresVerify && !tags.length) return;
      unitsTotal += 1;
      if (uOutdated > 0) unitsOutdated += 1;
      else if (uUnpinned > 0) unitsUnpinned += 1;
      else if (hasOk) unitsOk += 1;
      else unitsMissing += 1;
    });

    return {
      implState: implState,
      unitsTotal: unitsTotal,
      unitsOk: unitsOk,
      unitsOutdated: unitsOutdated,
      unitsUnpinned: unitsUnpinned,
      unitsMissing: unitsMissing,
      outdatedCount: outdatedCount,
      unpinnedCount: unpinnedCount
    };
  }

  function analyzeIngressImplementation(ing) {
    var tags = ing.tags || [];
    var outdatedCount = tags.filter(function (t) { return classifyTag(t) === 'outdated'; }).length;
    var unpinnedCount = tags.filter(function (t) { return classifyTag(t) === 'unpinned'; }).length;
    var hasOk = tags.some(function (t) { return classifyTag(t) === 'ok'; });
    var state = outdatedCount > 0 ? 'outdated' : (unpinnedCount > 0 ? 'unpinned' : (hasOk ? 'ok' : 'missing'));
    return {
      state: state,
      outdatedCount: outdatedCount,
      unpinnedCount: unpinnedCount
    };
  }

  function implStateBadge(st) {
    if (st === 'ok') return '<span class="badge badge-ok">@implements &middot; pinned</span>';
    if (st === 'outdated') return '<span class="badge badge-stale">@implements &middot; outdated</span>';
    if (st === 'unpinned') return '<span class="badge badge-unpinned">@implements &middot; not pinned</span>';
    if (st === 'not_traceable') return '<span class="badge badge-neutral">not traceable</span>';
    return '<span class="badge badge-missing">missing @implements</span>';
  }

  async function renderImplementationReport(route, seq) {
    var results = await Promise.all([
      api('/api/report'),
      api('/api/domains').catch(function () { return []; })
    ]);
    if (!isCurrent(seq)) return;

    var report = results[0] || {};
    var domains = Array.isArray(results[1]) ? results[1] : [];
    var rules = Array.isArray(report.rules) ? report.rules : [];
    var ingresses = Array.isArray(report.ingresses) ? report.ingresses : [];

    var analyzed = rules.map(function (r) {
      return { rule: r, stats: analyzeRuleImplementation(r) };
    });
    var analyzedIngresses = ingresses.map(function (ing) {
      return { ingress: ing, stats: analyzeIngressImplementation(ing) };
    });

    // Global & per-domain aggregation
    var totals = {
      traceable: 0,
      implOk: 0,
      implMissing: 0,
      implOutdated: 0,
      implUnpinned: 0,
      rulesOutdated: 0,
      rulesUnpinned: 0,
      unitsTotal: 0,
      unitsOk: 0,
      outdatedTags: 0,
      unpinnedTags: 0,
      fullyCovered: 0,
      partialUnits: 0,
      notTraceable: 0
    };
    var healthByDomain = {};
    domains.forEach(function (d) {
      healthByDomain[d.domain] = { domain: d.domain, prefix: d.prefix, title: d.title, rules: 0, implOk: 0, units: 0, unitsOk: 0, outdated: 0, unpinned: 0 };
    });

    analyzed.forEach(function (entry) {
      var r = entry.rule;
      var s = entry.stats;
      if (!healthByDomain[r.domain]) {
        healthByDomain[r.domain] = { domain: r.domain, prefix: '', title: r.domain, rules: 0, implOk: 0, units: 0, unitsOk: 0, outdated: 0, unpinned: 0 };
      }
      var dh = healthByDomain[r.domain];
      if (!r.traceable) {
        totals.notTraceable += 1;
        return;
      }
      totals.traceable += 1;
      dh.rules += 1;
      totals.unitsTotal += s.unitsTotal;
      totals.unitsOk += s.unitsOk;
      totals.outdatedTags += s.outdatedCount;
      totals.unpinnedTags += s.unpinnedCount;
      dh.units += s.unitsTotal;
      dh.unitsOk += s.unitsOk;
      dh.outdated += s.outdatedCount;
      dh.unpinned += s.unpinnedCount;

      if (s.implState === 'ok') { totals.implOk += 1; dh.implOk += 1; }
      else if (s.implState === 'outdated') totals.implOutdated += 1;
      else if (s.implState === 'unpinned') totals.implUnpinned += 1;
      else totals.implMissing += 1;

      if (s.outdatedCount > 0) totals.rulesOutdated += 1;
      if (s.unpinnedCount > 0) totals.rulesUnpinned += 1;

      if (s.implState === 'ok' && s.unitsMissing === 0 && s.unitsOutdated === 0 && s.unitsUnpinned === 0) totals.fullyCovered += 1;
      else if (s.unitsMissing > 0 || s.unitsOutdated > 0 || s.unitsUnpinned > 0) totals.partialUnits += 1;
    });

    var ingTotals = { ok: 0, outdated: 0, unpinned: 0, missing: 0 };
    analyzedIngresses.forEach(function (entry) {
      var st = entry.stats;
      totals.outdatedTags += st.outdatedCount;
      totals.unpinnedTags += st.unpinnedCount;
      if (st.state === 'ok') ingTotals.ok += 1;
      else if (st.state === 'outdated') ingTotals.outdated += 1;
      else if (st.state === 'unpinned') ingTotals.unpinned += 1;
      else ingTotals.missing += 1;
    });

    var implPct = totals.traceable > 0 ? Math.round((totals.implOk / totals.traceable) * 100) : 0;
    var unitPct = totals.unitsTotal > 0 ? Math.round((totals.unitsOk / totals.unitsTotal) * 100) : 0;
    var ingPct = ingresses.length > 0 ? Math.round((ingTotals.ok / ingresses.length) * 100) : 100;

    var initialFilter = route.query.get('filter') || 'all';
    if (initialFilter === 'stale') initialFilter = 'outdated';

    var current = {
      tab: route.query.get('tab') === 'ingresses' ? 'ingresses' : 'rules',
      filter: initialFilter,
      ingressFilter: route.query.get('ing_filter') || 'all',
      domain: route.query.get('domain') || '',
      search: route.query.get('q') || ''
    };

    var domainNames = Object.keys(healthByDomain).sort();

    function renderDomainBars() {
      var el = document.getElementById('report-domain-bars');
      if (!el) return;
      el.innerHTML = domainNames.map(function (dn) {
        var h = healthByDomain[dn];
        var rp = h.rules > 0 ? Math.round((h.implOk / h.rules) * 100) : 100;
        var up = h.units > 0 ? Math.round((h.unitsOk / h.units) * 100) : 100;
        var active = current.domain === dn;
        var statusChips = '';
        if (h.outdated > 0) statusChips += '<span class="badge badge-stale">' + esc(h.outdated) + ' outdated</span>';
        if (h.unpinned > 0) statusChips += '<span class="badge badge-unpinned">' + esc(h.unpinned) + ' not pinned</span>';
        if (!statusChips) statusChips = '<span class="mono small muted">' + esc(rp) + '%</span>';
        return '<button type="button" class="domain-bar-card' + (active ? ' is-active' : '') + '" data-rep-dom="' + esc(dn) + '">' +
          '<div style="display:flex; justify-content:space-between; align-items:center; gap:0.4rem; flex-wrap:wrap;">' +
            '<strong>' + esc(dn) + '</strong>' +
            '<span style="display:inline-flex; gap:0.3rem; flex-wrap:wrap;">' + statusChips + '</span>' +
          '</div>' +
          '<div class="progress progress-sm"><div class="progress-bar" style="width:' + esc(rp) + '%"></div></div>' +
          '<div class="progress-label"><span>Pinned impl: ' + esc(h.implOk) + '/' + esc(h.rules) + '</span><span>Units: ' + esc(h.unitsOk) + '/' + esc(h.units) + ' (' + esc(up) + '%)</span></div>' +
        '</button>';
      }).join('');
    }

    var REPORT_PAGE_SIZE = 50;
    var reportRuleLimit = REPORT_PAGE_SIZE;

    function renderRuleRows() {
      var q = current.search.trim().toLowerCase();
      var list = analyzed.filter(function (entry) {
        var r = entry.rule;
        var s = entry.stats;
        if (current.domain && r.domain !== current.domain) return false;
        if (current.filter === 'missing' && s.implState !== 'missing') return false;
        if (current.filter === 'outdated' && s.outdatedCount === 0) return false;
        if (current.filter === 'unpinned' && s.unpinnedCount === 0) return false;
        if (current.filter === 'partial' && !(s.unitsMissing > 0 || s.unitsOutdated > 0 || s.unitsUnpinned > 0)) return false;
        if (current.filter === 'covered' && !(r.traceable && s.implState === 'ok' && s.unitsMissing === 0 && s.unitsOutdated === 0 && s.unitsUnpinned === 0)) return false;
        if (current.filter === 'untraceable' && r.traceable) return false;
        if (q) {
          var hay = (r.id + ' ' + (r.title || '') + ' ' + (r.domain || '')).toLowerCase();
          if (hay.indexOf(q) === -1) return false;
        }
        return true;
      });

      if (!list.length) return '<div class="card"><p class="empty-state">No rules match the current implementation filters.</p></div>';

      var visible = list.slice(0, reportRuleLimit);
      var autoOpen = visible.length <= 10;
      var remaining = list.length - visible.length;

      var cardsHtml = visible.map(function (entry) {
        var r = entry.rule;
        var s = entry.stats;
        var implTags = (r.tags || []).filter(function (t) { return t.kind === 'implements'; });
        var implSnippet = '// @implements(' + r.id + '#' + (r.hash || '') + ')';
        var shouldOpen = autoOpen && (s.outdatedCount > 0 || s.unpinnedCount > 0);

        var implLocationsHtml = implTags.length
          ? '<ul class="plain-list">' + implTags.map(function (t) {
              return '<li>' + tagUsageRowHtml(t, r.id, r.hash, false) + '</li>';
            }).join('') + '</ul>'
          : '<p class="small muted" style="margin:0">No <code>@implements</code> tag found in source code.</p>';

        var unitsHtml = !(r.units && r.units.length)
          ? '<p class="empty-state">No verification units.</p>'
          : '<div class="table-wrap"><table class="data-table">' +
              '<thead><tr><th scope="col">Unit</th><th scope="col">Required</th><th scope="col">Locations &amp; pin status</th><th scope="col">Copy tag</th></tr></thead>' +
              '<tbody>' + r.units.map(function (u) {
                var tags = u.tags || [];
                var verifyKinds = (u.verify || []).length
                  ? u.verify.map(function (k) { return '<span class="chip">' + esc(k) + '</span>'; }).join(' ')
                  : '<span class="muted small">optional</span>';
                var locs = tags.length
                  ? '<div class="tag-usage-stack">' + tags.map(function (t) {
                      return tagUsageRowHtml(t, u.id, u.hash, true);
                    }).join('') + '</div>'
                  : ((u.verify && u.verify.length) ? '<span class="badge badge-missing">MISSING</span>' : '<span class="muted small">&mdash;</span>');
                var copyKind = (u.verify && u.verify.length) ? u.verify[0] : 'test';
                var tagSnippet = '// @' + copyKind + '(' + u.id + '#' + (u.hash || '') + ')';
                return '<tr>' +
                  '<td><div class="report-unit-row"><strong class="mono">' + esc(u.id) + '</strong><span class="small muted">' + esc(u.description || '') + '</span></div></td>' +
                  '<td>' + verifyKinds + '</td>' +
                  '<td>' + locs + '</td>' +
                  '<td><button type="button" class="tag-copy-btn" data-copy="' + esc(tagSnippet) + '" title="Copy pinned verification tag">@' + esc(copyKind) + '</button></td>' +
                '</tr>';
              }).join('') + '</tbody></table></div>';

        return '<details class="doc-details"' + (shouldOpen ? ' open' : '') + '>' +
          '<summary>' +
            '<span style="display:inline-flex; align-items:center; gap:0.5rem; flex-wrap:wrap; min-width:0;">' +
              '<a class="mono" href="#/rules/' + esc(encodeURIComponent(r.id)) + '" data-stop-summary="1">' + esc(r.id) + '</a>' +
              '<span class="chip">' + esc(r.domain) + '</span>' +
              implStateBadge(s.implState) +
              (s.outdatedCount > 0 ? '<span class="badge badge-stale">' + esc(s.outdatedCount) + ' outdated</span>' : '') +
              (s.unpinnedCount > 0 ? '<span class="badge badge-unpinned">' + esc(s.unpinnedCount) + ' not pinned</span>' : '') +
              (s.unitsTotal > 0 ? '<span class="chip">' + esc(s.unitsOk) + '/' + esc(s.unitsTotal) + ' units</span>' : '') +
              '<span class="small muted" style="font-weight:450">' + esc(r.title || '') + '</span>' +
            '</span>' +
            '<span style="display:inline-flex; align-items:center; gap:0.45rem; flex-shrink:0;">' +
              (r.traceable ? '<button type="button" class="tag-copy-btn" data-copy="' + esc(implSnippet) + '">Copy @implements</button>' : '') +
            '</span>' +
          '</summary>' +
          '<div class="doc-details-body stack">' +
            '<div><h3 class="section-title" style="margin-top:0">Implementation tags</h3>' + implLocationsHtml + '</div>' +
            ((r.ingresses && r.ingresses.length) ? '<div><h3 class="section-title" style="margin-top:0">Ingress points</h3>' + linkListHtml(r.ingresses) + '</div>' : '') +
            '<div><h3 class="section-title" style="margin-top:0">Verification units</h3>' + unitsHtml + '</div>' +
          '</div>' +
        '</details>';
      }).join('');

      if (remaining > 0) {
        cardsHtml += '<div class="card"><div class="form-actions">' +
          '<button type="button" class="button button-small" id="report-rules-more">Show ' + esc(Math.min(REPORT_PAGE_SIZE, remaining)) + ' more rules (' + esc(remaining) + ' remaining)</button>' +
          '<button type="button" class="button button-small button-quiet" id="report-rules-all">Show all ' + esc(list.length) + '</button>' +
        '</div></div>';
      }
      return cardsHtml;
    }

    function renderIngressRows() {
      var q = current.search.trim().toLowerCase();
      var list = analyzedIngresses.filter(function (entry) {
        var ing = entry.ingress;
        var st = entry.stats;
        if (current.ingressFilter !== 'all' && st.state !== current.ingressFilter) return false;
        if (q && (ing.id + ' ' + (ing.operation || '') + ' ' + (ing.actor || '')).toLowerCase().indexOf(q) === -1) return false;
        return true;
      });
      if (!list.length) return '<div class="card"><p class="empty-state">No ingress points match the filter.</p></div>';
      return '<section class="card"><div class="table-wrap"><table class="data-table">' +
        '<thead><tr><th scope="col">Ingress</th><th scope="col">Operation</th><th scope="col">Rules</th><th scope="col">Tags &amp; pin status</th><th scope="col">Copy tag</th></tr></thead>' +
        '<tbody>' + list.map(function (entry) {
          var ing = entry.ingress;
          var tags = ing.tags || [];
          var tagsHtml = tags.length
            ? '<div class="tag-usage-stack">' + tags.map(function (t) {
                return tagUsageRowHtml(t, ing.id, ing.hash, true);
              }).join('') + '</div>'
            : '<span class="badge badge-missing">MISSING</span>';
          var snippet = '// @implements(' + ing.id + '#' + (ing.hash || '') + ')';
          return '<tr>' +
            '<td class="id-cell"><a href="#/ingresses/' + esc(encodeURIComponent(ing.id)) + '">' + esc(ing.id) + '</a></td>' +
            '<td class="mono break">' + esc(ing.operation || '') + '</td>' +
            '<td>' + (ing.rules || []).map(documentLink).join(' ') + '</td>' +
            '<td>' + tagsHtml + '</td>' +
            '<td><button type="button" class="tag-copy-btn" data-copy="' + esc(snippet) + '" title="Copy pinned @implements tag">@implements</button></td>' +
          '</tr>';
        }).join('') + '</tbody></table></div></section>';
    }

    function renderMatrix() {
      writeHashQuery('/report', {
        tab: current.tab === 'ingresses' ? 'ingresses' : '',
        filter: current.filter !== 'all' ? current.filter : '',
        ing_filter: current.ingressFilter !== 'all' ? current.ingressFilter : '',
        domain: current.domain,
        q: current.search.trim()
      });
      var el = document.getElementById('report-matrix');
      if (el) {
        el.innerHTML = current.tab === 'ingresses' ? renderIngressRows() : renderRuleRows();
        var moreBtn = document.getElementById('report-rules-more');
        if (moreBtn) moreBtn.addEventListener('click', function () { reportRuleLimit += REPORT_PAGE_SIZE; renderMatrix(); });
        var allBtn = document.getElementById('report-rules-all');
        if (allBtn) allBtn.addEventListener('click', function () { reportRuleLimit = analyzed.length; renderMatrix(); });
      }
      renderDomainBars();
      var domSel = document.getElementById('report-domain');
      if (domSel) domSel.value = current.domain;
    }

    var filterPills = [
      { key: 'all', label: 'All', count: rules.length },
      { key: 'missing', label: 'Missing @implements', count: totals.implMissing },
      { key: 'outdated', label: 'Outdated', count: totals.rulesOutdated },
      { key: 'unpinned', label: 'Not pinned', count: totals.rulesUnpinned },
      { key: 'partial', label: 'Partial units', count: totals.partialUnits },
      { key: 'covered', label: 'Fully covered', count: totals.fullyCovered },
      { key: 'untraceable', label: 'Not traceable', count: totals.notTraceable }
    ];

    var ingressFilterPills = [
      { key: 'all', label: 'All', count: ingresses.length },
      { key: 'missing', label: 'Missing', count: ingTotals.missing },
      { key: 'outdated', label: 'Outdated', count: ingTotals.outdated },
      { key: 'unpinned', label: 'Not pinned', count: ingTotals.unpinned },
      { key: 'ok', label: 'Pinned OK', count: ingTotals.ok }
    ];

    var domainOptions = '<option value="">All domains</option>' + domainNames.map(function (dn) {
      return '<option value="' + esc(dn) + '"' + (dn === current.domain ? ' selected' : '') + '>' + esc(dn) + '</option>';
    }).join('');

    app.innerHTML = pageHeaderHtml(
      'Implementation report',
      'Live traceability matrix between specification rules, units, ingress points and source code tags (pinned, outdated, not pinned, missing).',
      '<a class="button button-quiet" href="#/verify">Verification gaps</a>' + refreshButtonHtml()
    ) +
      '<div class="stack">' +
        '<section class="stats-grid">' +
          '<div class="stat-card' + (implPct === 100 && totals.traceable > 0 ? ' stat-card--ok' : '') + '">' +
            '<div class="stat-head"><span>Implemented (pinned)</span></div>' +
            '<p class="stat-value">' + esc(implPct) + '%</p>' +
            '<div class="stat-meta"><span><strong>' + esc(totals.implOk) + '</strong> / ' + esc(totals.traceable) + ' traceable</span></div>' +
          '</div>' +
          '<div class="stat-card' + (unitPct === 100 && totals.unitsTotal > 0 ? ' stat-card--ok' : '') + '">' +
            '<div class="stat-head"><span>Units covered</span></div>' +
            '<p class="stat-value">' + esc(unitPct) + '%</p>' +
            '<div class="stat-meta"><span><strong>' + esc(totals.unitsOk) + '</strong> / ' + esc(totals.unitsTotal) + ' pinned units</span></div>' +
          '</div>' +
          '<div class="stat-card' + (totals.outdatedTags > 0 ? ' stat-card--alert' : ' stat-card--ok') + '">' +
            '<div class="stat-head"><span>Outdated tags</span></div>' +
            '<p class="stat-value">' + esc(totals.outdatedTags) + '</p>' +
            '<div class="stat-meta"><span>Hash mismatch &middot; run tropis ack</span></div>' +
          '</div>' +
          '<div class="stat-card' + (totals.unpinnedTags > 0 ? ' stat-card--warn' : ' stat-card--ok') + '">' +
            '<div class="stat-head"><span>Not pinned tags</span></div>' +
            '<p class="stat-value">' + esc(totals.unpinnedTags) + '</p>' +
            '<div class="stat-meta"><span>Missing #hash pin</span></div>' +
          '</div>' +
          '<div class="stat-card' + (totals.implMissing > 0 ? ' stat-card--alert' : ' stat-card--ok') + '">' +
            '<div class="stat-head"><span>Missing @implements</span></div>' +
            '<p class="stat-value">' + esc(totals.implMissing) + '</p>' +
            '<div class="stat-meta"><span>Traceable rules without tag</span></div>' +
          '</div>' +
          '<div class="stat-card' + (ingPct === 100 && ingresses.length > 0 ? ' stat-card--ok' : '') + '">' +
            '<div class="stat-head"><span>Ingress coverage</span></div>' +
            '<p class="stat-value">' + esc(ingPct) + '%</p>' +
            '<div class="stat-meta"><span><strong>' + esc(ingTotals.ok) + '</strong> / ' + esc(ingresses.length) + ' pinned</span></div>' +
          '</div>' +
        '</section>' +

        (domains.length ? '<section class="card">' + mermaidWidgetHtml('report-health-graph', 'Implementation health by domain (green = pinned & covered, brass = partial or unpinned, red = missing or outdated)', '') + '</section>' : '') +

        '<section class="card">' +
          '<div class="card-header"><h2>Progress by domain</h2><span class="small muted">Click a domain to filter the matrix below</span></div>' +
          '<div id="report-domain-bars" class="domain-bars-grid"></div>' +
        '</section>' +

        '<section class="card">' +
          '<div class="toolbar-row">' +
            '<div class="pill-tabs" role="tablist" aria-label="Report section">' +
              '<button type="button" role="tab" class="pill-tab" data-rep-tab="rules" aria-selected="' + String(current.tab === 'rules') + '">Rules <span class="pill-count">' + esc(rules.length) + '</span></button>' +
              '<button type="button" role="tab" class="pill-tab" data-rep-tab="ingresses" aria-selected="' + String(current.tab === 'ingresses') + '">Ingresses <span class="pill-count">' + esc(ingresses.length) + '</span></button>' +
            '</div>' +
            '<div class="filter-bar" style="margin-bottom:0">' +
              '<div class="field" style="max-width:220px;"><input type="search" id="report-search" value="' + esc(current.search) + '" placeholder="Search ID or title..." aria-label="Search report"></div>' +
              '<div class="field field-compact"><select id="report-domain" aria-label="Filter by domain">' + domainOptions + '</select></div>' +
            '</div>' +
          '</div>' +
          '<div id="report-rule-filters" class="pill-tabs" role="tablist" aria-label="Filter rule implementation status"' + (current.tab === 'ingresses' ? ' hidden' : '') + '>' +
            filterPills.map(function (p) {
              return '<button type="button" role="tab" class="pill-tab" data-rep-filter="' + esc(p.key) + '" aria-selected="' + String(current.filter === p.key) + '">' +
                esc(p.label) + ' <span class="pill-count">' + esc(p.count) + '</span></button>';
            }).join('') +
          '</div>' +
          '<div id="report-ingress-filters" class="pill-tabs" role="tablist" aria-label="Filter ingress implementation status"' + (current.tab !== 'ingresses' ? ' hidden' : '') + '>' +
            ingressFilterPills.map(function (p) {
              return '<button type="button" role="tab" class="pill-tab" data-rep-ing-filter="' + esc(p.key) + '" aria-selected="' + String(current.ingressFilter === p.key) + '">' +
                esc(p.label) + ' <span class="pill-count">' + esc(p.count) + '</span></button>';
            }).join('') +
          '</div>' +
        '</section>' +

        '<div id="report-matrix" class="stack"></div>' +
      '</div>';

    bindRefreshButtons();
    renderMatrix();

    if (domains.length) {
      var g = buildDomainsMermaid(domains, 'LR', healthByDomain);
      renderMermaidBox('report-health-graph', g.code, { nodeRoutes: g.nodeRoutes });
    }

    Array.prototype.forEach.call(app.querySelectorAll('[data-rep-tab]'), function (btn) {
      btn.addEventListener('click', function () {
        current.tab = btn.getAttribute('data-rep-tab') || 'rules';
        Array.prototype.forEach.call(app.querySelectorAll('[data-rep-tab]'), function (b) {
          b.setAttribute('aria-selected', String(b === btn));
        });
        var rf = document.getElementById('report-rule-filters');
        if (rf) rf.hidden = current.tab === 'ingresses';
        var inf = document.getElementById('report-ingress-filters');
        if (inf) inf.hidden = current.tab !== 'ingresses';
        renderMatrix();
      });
    });

    Array.prototype.forEach.call(app.querySelectorAll('[data-rep-filter]'), function (btn) {
      btn.addEventListener('click', function () {
        current.filter = btn.getAttribute('data-rep-filter') || 'all';
        reportRuleLimit = REPORT_PAGE_SIZE;
        Array.prototype.forEach.call(app.querySelectorAll('[data-rep-filter]'), function (b) {
          b.setAttribute('aria-selected', String(b === btn));
        });
        renderMatrix();
      });
    });

    Array.prototype.forEach.call(app.querySelectorAll('[data-rep-ing-filter]'), function (btn) {
      btn.addEventListener('click', function () {
        current.ingressFilter = btn.getAttribute('data-rep-ing-filter') || 'all';
        Array.prototype.forEach.call(app.querySelectorAll('[data-rep-ing-filter]'), function (b) {
          b.setAttribute('aria-selected', String(b === btn));
        });
        renderMatrix();
      });
    });

    document.getElementById('report-domain').addEventListener('change', function (e) {
      current.domain = e.target.value;
      reportRuleLimit = REPORT_PAGE_SIZE;
      renderMatrix();
    });
    document.getElementById('report-search').addEventListener('input', debounce(function (e) {
      current.search = e.target.value;
      reportRuleLimit = REPORT_PAGE_SIZE;
      renderMatrix();
    }, 150));

    document.getElementById('report-domain-bars').addEventListener('click', function (e) {
      var card = e.target.closest('[data-rep-dom]');
      if (!card) return;
      var dn = card.getAttribute('data-rep-dom');
      current.domain = current.domain === dn ? '' : dn;
      reportRuleLimit = REPORT_PAGE_SIZE;
      renderMatrix();
    });
  }

  // ---------------------------------------------------------------------------
  // Comments list view (WEB-CMT-001)
  // ---------------------------------------------------------------------------

  function commentsListHtml(comments) {
    var list = Array.isArray(comments) ? comments : [];
    if (!list.length) return '<p class="empty-state">No comments match the current filters.</p>';
    return '<div class="comment-thread">' + list.map(function (comment) {
      var replies = Array.isArray(comment.replies) ? comment.replies : [];
      var resolved = String(comment.status || '').toLowerCase() === 'resolved';
      return '<article class="comment' + (resolved ? ' resolved' : '') + '">' +
        '<div class="comment-header">' +
          '<span class="comment-meta"><strong>' + esc(comment.author) + '</strong> &middot; ' +
            '<span class="mono">' + esc(comment.id) + '</span> &middot; ' + esc(comment.at || '') + '</span>' +
          commentStatusBadge(comment.status) +
        '</div>' +
        '<p class="comment-meta">Target: ' + commentTargetLink(comment.target) + '</p>' +
        '<p class="comment-body">' + esc(comment.text) + '</p>' +
        (replies.length ? '<ul class="replies">' + replies.map(replyHtml).join('') + '</ul>' : '') +
      '</article>';
    }).join('') + '</div>';
  }

  async function renderCommentsList(route, seq) {
    var current = {
      target: route.query.get('target') || '',
      status: ['', 'open', 'resolved'].indexOf(route.query.get('status') || '') !== -1 ? (route.query.get('status') || '') : ''
    };
    var comments = await api(withQuery('/api/comments', current));
    if (!isCurrent(seq)) return;

    app.innerHTML = pageHeaderHtml('Comments', 'All review comments across documents and specification files.', refreshButtonHtml()) +
      '<section class="card">' +
        '<div class="toolbar-row">' +
          '<div class="pill-tabs" role="tablist" aria-label="Filter comments by status">' +
            ['', 'open', 'resolved'].map(function (st) {
              var label = st === '' ? 'All' : (st === 'open' ? 'Open' : 'Resolved');
              return '<button type="button" role="tab" class="pill-tab" data-cmt-status="' + esc(st) + '" aria-selected="' + String(current.status === st) + '">' + esc(label) + '</button>';
            }).join('') +
          '</div>' +
          '<form class="filter-bar" id="comments-filter-form" style="margin-bottom:0">' +
            '<div class="field" style="max-width:260px;"><input type="search" id="comments-filter-target" value="' + esc(current.target) + '" placeholder="Target ID or file:PATH" aria-label="Filter by target"></div>' +
            '<button type="submit" class="button button-small">Apply</button>' +
          '</form>' +
        '</div>' +
        '<div id="comments-results">' + commentsListHtml(comments) + '</div>' +
      '</section>';

    bindRefreshButtons();

    async function refreshList() {
      writeHashQuery('/comments', { target: current.target.trim(), status: current.status });
      var el = document.getElementById('comments-results');
      if (!el) return;
      el.innerHTML = '<p class="loading" role="status">Loading...</p>';
      try {
        var fresh = await api(withQuery('/api/comments', { target: current.target.trim(), status: current.status }));
        if (!el.isConnected) return;
        el.innerHTML = commentsListHtml(fresh);
      } catch (error) {
        if (!el.isConnected) return;
        el.innerHTML = '<div id="comments-list-error"></div>';
        showErrorIn(document.getElementById('comments-list-error'), error, 'Could not load comments.');
      }
    }

    Array.prototype.forEach.call(app.querySelectorAll('[data-cmt-status]'), function (btn) {
      btn.addEventListener('click', function () {
        current.status = btn.getAttribute('data-cmt-status') || '';
        Array.prototype.forEach.call(app.querySelectorAll('[data-cmt-status]'), function (b) {
          b.setAttribute('aria-selected', String(b === btn));
        });
        refreshList();
      });
    });

    document.getElementById('comments-filter-form').addEventListener('submit', function (e) {
      e.preventDefault();
      current.target = document.getElementById('comments-filter-target').value;
      refreshList();
    });
  }

  // ---------------------------------------------------------------------------
  // Global keyboard shortcuts & Initialization
  // ---------------------------------------------------------------------------

  function isTypingTarget(el) {
    if (!el) return false;
    var tag = (el.tagName || '').toUpperCase();
    return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || el.isContentEditable;
  }

  async function init() {
    state.staticMode = Boolean(document.querySelector('meta[name="tropis-pages"][content="static"]'));
    if (state.staticMode) {
      document.body.classList.add('is-static');
      var sidebarNote = document.getElementById('sidebar-note');
      if (sidebarNote) {
        sidebarNote.textContent = 'Static snapshot — read-only documentation generated by tropis pages.';
      }
    }
    state.token = readStoredToken();
    updateTokenButton();
    applyTheme(readStoredTheme());

    var kbdEl = document.getElementById('search-kbd');
    if (kbdEl && !/Mac|iPhone|iPad/i.test(navigator.platform || '')) {
      kbdEl.textContent = 'Ctrl K';
    }

    var tokenButton = document.getElementById('token-button');
    if (tokenButton) {
      tokenButton.addEventListener('click', async function () {
        if (!state.reviewAuthRequired) {
          showToast('Review token is disabled (--no-token on loopback).', 'info');
          return;
        }
        var token = await askToken('Enter the terminal review token printed by tropis serve. The token stays in this session only.');
        if (token) showToast('Review token stored for this tab session.', 'success');
      });
    }

    var themeButton = document.getElementById('theme-button');
    if (themeButton) {
      themeButton.addEventListener('click', function () {
        var order = ['auto', 'light', 'dark'];
        var next = order[(order.indexOf(state.theme) + 1) % order.length];
        applyTheme(next);
        rerenderActiveMermaid();
      });
    }

    var searchButton = document.getElementById('quick-search-button');
    if (searchButton) {
      searchButton.addEventListener('click', openCommandPalette);
    }

    document.addEventListener('click', function (event) {
      var stopLink = event.target && event.target.closest ? event.target.closest('[data-stop-summary]') : null;
      if (stopLink) {
        event.stopPropagation();
      }
      var copyBtn = event.target && event.target.closest ? event.target.closest('[data-copy]') : null;
      if (copyBtn) {
        event.preventDefault();
        event.stopPropagation();
        copyToClipboard(copyBtn.getAttribute('data-copy'), copyBtn);
      }
    });

    document.addEventListener('keydown', function (event) {
      if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === 'k') {
        event.preventDefault();
        openCommandPalette();
        return;
      }
      if (event.key === 'Escape' && drawerState.el && drawerState.el.classList.contains('is-open')) {
        event.preventDefault();
        closeGraphDrawer();
        return;
      }
      var fsWidget = document.querySelector('.mermaid-widget.is-fullscreen');
      if (fsWidget) {
        if (event.key === 'Escape') {
          event.preventDefault();
          setMermaidFullscreen(fsWidget, false);
          return;
        }
        if (!isTypingTarget(document.activeElement)) {
          var fsStage = fsWidget.querySelector('.mermaid-stage');
          if (fsStage && fsStage._mz) {
            if (event.key === '+' || event.key === '=') { event.preventDefault(); fsStage._mz.zoomBy(1.25); return; }
            if (event.key === '-' || event.key === '_') { event.preventDefault(); fsStage._mz.zoomBy(0.8); return; }
            if (event.key === '0') { event.preventDefault(); fsStage._mz.fit(); return; }
            if (event.key === '1') { event.preventDefault(); fsStage._mz.reset100(); return; }
          }
        }
      }
      if (document.querySelector('.modal-backdrop') || isTypingTarget(document.activeElement)) return;
      if (event.key === '[') {
        var prev = document.getElementById('queue-prev');
        if (prev && prev.href) { event.preventDefault(); window.location.hash = prev.getAttribute('href'); }
      } else if (event.key === ']') {
        var next = document.getElementById('queue-next');
        if (next && next.href) { event.preventDefault(); window.location.hash = next.getAttribute('href'); }
      }
    });

    initTermTooltips();
    window.addEventListener('hashchange', function () {
      closeGraphDrawer();
      document.body.classList.remove('has-mermaid-fullscreen');
      renderRoute({ preserveScroll: false });
    });

    var skipLink = document.getElementById('skip-link');
    if (skipLink) {
      skipLink.addEventListener('click', function () {
        var main = document.getElementById('main-content');
        if (main) main.focus();
      });
    }

    var initialRoute = parseHash();
    var initialName = initialRoute.parts[0] || 'overview';
    if (initialName !== 'overview') {
      refreshNavCounts();
    }
    await renderRoute({ preserveScroll: false });
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();
