/* Embedded single-page interface for the local specification server. */
(function () {
  'use strict';

  var TOKEN_KEY = 'spec_review_token';
  var app = document.getElementById('app');
  var tooltipEl = document.getElementById('term-tooltip');
  var toastRegion = document.getElementById('toast-region');

  var state = {
    token: '',
    seq: 0,
    dialogSeq: 0,
    idSeq: 0
  };

  // ---------------------------------------------------------------------------
  // Escaping and small helpers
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
      details.forEach(function (detail) {
        var li = document.createElement('li');
        li.textContent = String(detail);
        ul.appendChild(li);
      });
      el.appendChild(ul);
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
    }, type === 'error' ? 7000 : 4500);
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

  // ---------------------------------------------------------------------------
  // Token storage
  // ---------------------------------------------------------------------------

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
    var hasToken = !!state.token;
    button.textContent = hasToken ? 'Review token: set' : 'Review token: not set';
    button.setAttribute('aria-label', hasToken
      ? 'Review token is set for this session. Select to change it.'
      : 'Review token is not set. Select to enter it.');
  }

  function storeToken(value) {
    var token = value ? String(value) : '';
    state.token = token;
    try {
      if (token) {
        window.sessionStorage.setItem(TOKEN_KEY, token);
      } else {
        window.sessionStorage.removeItem(TOKEN_KEY);
      }
    } catch (error) {
      // Session storage can be blocked. Keep the token in memory only.
    }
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

  async function api(path, options) {
    var opts = options || {};
    var method = opts.method || 'GET';
    var init = {
      method: method,
      headers: {},
      cache: 'no-store'
    };
    if (opts.body !== undefined) {
      init.headers['Content-Type'] = 'application/json';
      init.body = JSON.stringify(opts.body);
    }
    var token = opts.token !== undefined ? opts.token : (method !== 'GET' ? state.token : '');
    if (token) {
      init.headers['Authorization'] = 'Bearer ' + token;
    }
    var response;
    try {
      response = await fetch(path, init);
    } catch (error) {
      throw new ApiError(0, 'NETWORK_ERROR', 'Cannot reach the local server. Check that tropis serve is running.');
    }
    var payload = null;
    try {
      var text = await response.text();
      payload = text ? JSON.parse(text) : null;
    } catch (error) {
      payload = null;
    }
    if (!response.ok) {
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
    modal.className = 'modal';
    modal.setAttribute('role', 'dialog');
    modal.setAttribute('aria-modal', 'true');
    var titleId = 'dialog-title-' + String(++state.dialogSeq);
    modal.setAttribute('aria-labelledby', titleId);
    var heading = document.createElement('h2');
    heading.id = titleId;
    heading.textContent = title;
    var body = document.createElement('div');
    body.className = 'modal-body';
    var footer = document.createElement('div');
    footer.className = 'modal-footer';
    modal.appendChild(heading);
    modal.appendChild(body);
    modal.appendChild(footer);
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
      if (!items.length) {
        event.preventDefault();
        return;
      }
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
        try { previouslyFocused.focus(); } catch (error) { /* ignore focus restore errors */ }
      }
      if (typeof opts.onClose === 'function') opts.onClose();
    }

    backdrop.addEventListener('mousedown', function (event) {
      if (event.target === backdrop) close();
    });
    document.addEventListener('keydown', onKeyDown, true);
    document.body.appendChild(backdrop);

    var initial = modal.querySelector('input, select, textarea, button');
    if (initial) initial.focus();

    return {
      body: body,
      footer: footer,
      modal: modal,
      close: close
    };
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
        onClose: function () {
          if (!settled) {
            settled = true;
            resolve(false);
          }
        }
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
        onClose: function () {
          if (!settled) {
            settled = true;
            resolve(null);
          }
        }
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
      textarea.value = '';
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
        onClose: function () {
          if (!settled) {
            settled = true;
            resolve(null);
          }
        }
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
      input.value = '';
      field.appendChild(label);
      field.appendChild(input);
      var hint = document.createElement('span');
      hint.className = 'field-hint';
      hint.textContent = 'The token is in the terminal output of tropis serve. It stays in this tab session only.';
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
        if (event.key === 'Enter') {
          event.preventDefault();
          submit();
        }
      });

      dialog.footer.appendChild(cancelButton);
      dialog.footer.appendChild(saveButton);
      input.focus();
    });
  }

  async function ensureToken(promptMessage) {
    if (state.token) return state.token;
    return askToken(promptMessage || 'This review action needs the terminal review token that tropis serve prints.');
  }

  async function performReview(requestFn) {
    var attempt;
    for (attempt = 0; attempt < 3; attempt += 1) {
      var prompt = attempt > 0
        ? 'The review token was refused. Enter the terminal review token again.'
        : 'This review action needs the terminal review token that tropis serve prints.';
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
  // Badges, links and shared markup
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
    if (status === 'draft') return '<span class="badge badge-draft">draft</span>';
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
    var map = {
      open: 'badge-open',
      answered: 'badge-answered',
      resolved: 'badge-resolved',
      wontfix: 'badge-wontfix'
    };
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
    if (/^(ADR|TDR)-\d+$/.test(value)) {
      return '#/decisions/' + encodeURIComponent(value);
    }
    if (/^[A-Z]{2,4}-IN-\d{3}$/.test(value)) {
      return '#/ingresses/' + encodeURIComponent(value);
    }
    if (/^[A-Z]{2,4}-[A-Z]{2,6}-\d{3}$/.test(value)) {
      return '#/rules/' + encodeURIComponent(value);
    }
    return null;
  }

  function documentLink(target) {
    var route = documentRoute(target);
    if (!route) return '<span class="mono">' + esc(target) + '</span>';
    return '<a href="' + esc(route) + '">' + esc(target) + '</a>';
  }

  function commentTargetRoute(target) {
    var value = String(target == null ? '' : target);
    if (value.indexOf('file:') === 0) {
      return '#/files?path=' + encodeURIComponent(value.slice(5));
    }
    if (/^INB-\d+$/.test(value)) {
      return '#/inbox/' + encodeURIComponent(value);
    }
    return documentRoute(value);
  }

  function commentTargetLink(target) {
    var value = String(target == null ? '' : target);
    var route = commentTargetRoute(value);
    if (!route) return '<span class="mono">' + esc(value) + '</span>';
    return '<a href="' + esc(route) + '">' + esc(value) + '</a>';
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

  function renderErrorPage(error, route) {
    var status = error && error.status ? error.status : 0;
    var heading = status === 404 ? 'Not found' : (status === 0 ? 'Connection error' : 'Could not load view');
    var routeLabel = (route && route.parts && route.parts.length) ? route.parts.join(' / ') : 'overview';
    app.innerHTML =
      '<div class="stack">' +
        '<div class="card error-page">' +
          '<h1>' + esc(heading) + '</h1>' +
          '<div id="error-page-detail"></div>' +
          '<div class="form-actions" style="margin-top:0.8rem">' +
            '<button type="button" class="button" id="error-retry">Retry</button>' +
            '<a class="button" href="#/overview">Go to overview</a>' +
          '</div>' +
        '</div>' +
      '</div>';
    renderErrorIntoDocument(document.getElementById('error-page-detail'), error, 'View "' + routeLabel + '" failed.');
    var retry = document.getElementById('error-retry');
    if (retry) {
      retry.addEventListener('click', function () {
        reloadView({ preserveScroll: false });
      });
    }
  }

  function renderErrorIntoDocument(el, error, prefix) {
    showErrorIn(el, error, prefix);
  }

  // ---------------------------------------------------------------------------
  // Glossary terms and tooltips
  // ---------------------------------------------------------------------------

  function prepareTerms(terms) {
    if (!Array.isArray(terms)) return [];
    return terms.filter(function (t) {
      return t && t.term;
    }).map(function (t) {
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

  function highlightTerms(text, terms) {
    var raw = String(text == null ? '' : text);
    var list = prepareTerms(terms);
    if (!list.length) return esc(raw);
    var sorted = list.slice().sort(function (a, b) {
      return b.term.length - a.term.length;
    });
    var lookup = {};
    sorted.forEach(function (t) {
      var key = t.term.toLowerCase();
      if (!Object.prototype.hasOwnProperty.call(lookup, key)) lookup[key] = t;
    });
    var escapeRegExp = function (value) {
      return value.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
    };
    var pattern = sorted.map(function (t) { return escapeRegExp(t.term); }).join('|');
    var regex;
    try {
      regex = new RegExp('\\b(' + pattern + ')\\b', 'gi');
    } catch (error) {
      return esc(raw);
    }
    var out = '';
    var last = 0;
    var match;
    while ((match = regex.exec(raw)) !== null) {
      if (match[0].length === 0) {
        regex.lastIndex += 1;
        continue;
      }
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
    if (!list.length) {
      return '<p class="empty-state">No glossary terms are attached to this rule.</p>';
    }
    return '<dl class="def-list">' + list.map(function (term) {
      var exclusion = term.not.length
        ? '<span class="term-exclusion"><strong>Not:</strong> ' + esc(term.not.join(', ')) + '</span>'
        : '';
      return '<div><dt>' + termSpan(term, term.term) + '</dt><dd>' + esc(term.definition) + exclusion + '</dd></div>';
    }).join('') + '</dl>';
  }

  function initTermTooltips() {
    if (!tooltipEl || !app) return;

    function hideTooltip() {
      tooltipEl.hidden = true;
      tooltipEl.textContent = '';
    }

    function positionTooltip(termEl) {
      var rect = termEl.getBoundingClientRect();
      tooltipEl.style.left = '0px';
      tooltipEl.style.top = '0px';
      var tipRect = tooltipEl.getBoundingClientRect();
      var margin = 8;
      var left = rect.left;
      if (left + tipRect.width > window.innerWidth - margin) {
        left = window.innerWidth - margin - tipRect.width;
      }
      if (left < margin) left = margin;
      var top = rect.bottom + 6;
      if (top + tipRect.height > window.innerHeight - margin) {
        top = rect.top - tipRect.height - 6;
      }
      if (top < margin) top = margin;
      tooltipEl.style.left = Math.max(0, Math.round(left)) + 'px';
      tooltipEl.style.top = Math.max(0, Math.round(top)) + 'px';
    }

    function showTooltip(termEl) {
      if (!termEl) return;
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

    app.addEventListener('mouseover', function (event) {
      var target = event.target && event.target.closest ? event.target.closest('.term') : null;
      if (target) showTooltip(target);
    });
    app.addEventListener('mouseout', function (event) {
      var target = event.target && event.target.closest ? event.target.closest('.term') : null;
      if (target) hideTooltip();
    });
    app.addEventListener('focusin', function (event) {
      var target = event.target && event.target.closest ? event.target.closest('.term') : null;
      if (target) showTooltip(target);
    });
    app.addEventListener('focusout', function (event) {
      var target = event.target && event.target.closest ? event.target.closest('.term') : null;
      if (target) hideTooltip();
    });
    document.addEventListener('keydown', function (event) {
      if (event.key === 'Escape' && !tooltipEl.hidden) hideTooltip();
    });
    window.addEventListener('scroll', function () {
      if (!tooltipEl.hidden) hideTooltip();
    }, true);
    window.addEventListener('resize', function () {
      if (!tooltipEl.hidden) hideTooltip();
    });
  }

  // ---------------------------------------------------------------------------
  // Verification helpers and navigation gap count
  // ---------------------------------------------------------------------------

  function gapTotal(verification) {
    if (!verification) return 0;
    return (Number(verification.stale) || 0) +
      (Number(verification.missing) || 0) +
      (Number(verification.unknown) || 0) +
      (Number(verification.malformed) || 0) +
      (Number(verification.orphans) || 0);
  }

  function updateGapCount(verification) {
    var el = document.getElementById('nav-gap-count');
    if (!el) return;
    var gaps = gapTotal(verification);
    el.textContent = String(gaps);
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

  function refreshNavGapCount() {
    return api('/api/overview').then(function (overview) {
      if (overview && overview.verification) updateGapCount(overview.verification);
    }).catch(function () {
      // The navigation badge refresh is best effort.
    });
  }

  function verificationLocationsHtml(locations) {
    var list = Array.isArray(locations) ? locations : [];
    if (!list.length) return '<span class="muted">&mdash;</span>';
    return list.map(function (loc) {
      return fileLocationLink(loc.file, loc.line);
    }).join('<br>');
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
    html += '<thead><tr>' +
      '<th scope="col">Unit</th>' +
      '<th scope="col">Kind</th>' +
      '<th scope="col">Status</th>' +
      '<th scope="col">Locations</th>' +
      '<th scope="col">Hash</th>' +
      '</tr></thead><tbody>';
    list.forEach(function (row) {
      var unit = row.unit || row.document || '\u2014';
      html += '<tr>' +
        '<td class="break">' + esc(unit) + '</td>' +
        '<td>' + esc(row.kind || '') + '</td>' +
        '<td>' + verifyStatusBadge(row.status) + '</td>' +
        '<td>' + verificationLocationsHtml(row.locations) + '</td>' +
        '<td>' + verificationHashesHtml(row) + '</td>' +
        '</tr>';
    });
    html += '</tbody></table></div>';
    return html;
  }

  function verificationDocumentHtml(vdoc) {
    if (!vdoc) {
      return '<p class="empty-state">No verification data for this document.</p>';
    }
    var html = '<div class="editor-toolbar">' +
      '<span>Document status: ' + verifyStatusBadge(vdoc.status) +
      (vdoc.ok ? '' : ' <span class="badge badge-stale">gaps</span>') +
      '</span>' +
      '<span class="comment-meta">hash <span class="mono">' + esc(vdoc.hash || '') + '</span>' +
      (vdoc.rev ? ' &middot; rev ' + esc(vdoc.rev) : '') +
      '</span>' +
      '</div>';
    html += verificationRowsTableHtml(vdoc.rows, 'Verification rows for ' + (vdoc.id || 'document'));
    return html;
  }

  // ---------------------------------------------------------------------------
  // Comment thread panel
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
    var html = '<article class="comment' + (isOpen ? '' : ' resolved') +
      '" data-comment-id="' + esc(comment.id) + '">' +
      '<div class="comment-header">' +
        '<span class="comment-meta"><strong>' + esc(comment.author) + '</strong> &middot; ' +
          '<span class="mono">' + esc(comment.id) + '</span> &middot; ' + esc(comment.at || '') +
        '</span>' +
        commentStatusBadge(comment.status) +
      '</div>' +
      '<p class="comment-body">' + esc(comment.text) + '</p>';
    if (replies.length) {
      html += '<ul class="replies">' + replies.map(replyHtml).join('') + '</ul>';
    }
    if (isOpen) {
      var replyInputId = nextId('reply');
      html += '<div class="comment-actions">' +
        '<form class="inline-form comment-reply-form" data-role="reply-comment" data-comment-id="' +
          esc(comment.id) + '" novalidate>' +
          '<label for="' + replyInputId + '">Reply to ' + esc(comment.id) + '</label>' +
          '<input type="text" id="' + replyInputId + '" name="text" required placeholder="Write a reply...">' +
          '<button type="submit" class="button button-small">Reply</button>' +
        '</form>' +
        '<div class="form-actions">' +
          '<button type="button" class="button button-small" data-action="resolve-comment" data-comment-id="' +
            esc(comment.id) + '">Resolve comment</button>' +
        '</div>' +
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
        '<textarea id="' + addId + '" name="text" rows="3" required placeholder="Write a comment..."></textarea>' +
      '</div>' +
      '<div class="form-feedback" data-role="feedback"></div>' +
      '<div class="form-actions"><button type="submit" class="button button-primary">Add comment</button></div>' +
      '</form>';
  }

  function commentsPanelInner(comments, target) {
    var list = Array.isArray(comments) ? comments : [];
    var listHtml = list.length
      ? '<div class="comment-thread">' + list.map(commentHtml).join('') + '</div>'
      : '<p class="empty-state">No comments yet for ' + esc(target) + '.</p>';
    return '<div class="stack">' +
      '<div data-role="thread-error"></div>' +
      '<div data-role="comments-list">' + listHtml + '</div>' +
      commentAddFormHtml() +
      '</div>';
  }

  function commentsPanelHtml(comments, target) {
    return '<div class="comments-panel" data-comment-target="' + esc(target) + '">' +
      commentsPanelInner(comments, target) + '</div>';
  }

  function commentsCardHtml(target, comments, loadError) {
    var inner = loadError
      ? '<div class="stack"><div data-role="thread-error"></div>' + commentAddFormHtml() + '</div>'
      : commentsPanelInner(comments, target);
    return '<section class="card"><h2>Comments</h2>' +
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
          await refreshCommentsPanel(panel, target);
        } catch (error) {
          showErrorIn(feedback, error, 'Could not add comment.');
          if (button) button.disabled = false;
        }
      });
    }

    var replyForms = panel.querySelectorAll('form[data-role="reply-comment"]');
    Array.prototype.forEach.call(replyForms, function (form) {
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

    var resolveButtons = panel.querySelectorAll('button[data-action="resolve-comment"]');
    Array.prototype.forEach.call(resolveButtons, function (button) {
      button.addEventListener('click', async function () {
        var commentId = button.getAttribute('data-comment-id');
        var commentEl = button.closest('.comment');
        var feedback = commentEl ? commentEl.querySelector('[data-role="feedback"]') : null;
        clearFeedback(feedback);
        button.disabled = true;
        try {
          await api('/api/comments/' + encodeURIComponent(commentId) + '/resolve', {
            method: 'POST',
            body: {}
          });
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
  // Shared view helpers
  // ---------------------------------------------------------------------------

  function bindRefreshButtons() {
    var buttons = app.querySelectorAll('button[data-action="refresh"]');
    Array.prototype.forEach.call(buttons, function (button) {
      button.addEventListener('click', function () {
        reloadView({ preserveScroll: true });
      });
    });
  }

  function isCurrent(seq) {
    return seq === state.seq;
  }

  function pageHeaderHtml(title, subtitle, actionsHtml) {
    return '<div class="page-header">' +
      '<div>' +
        '<h1>' + esc(title) + '</h1>' +
        (subtitle ? '<p class="page-subtitle">' + subtitle + '</p>' : '') +
      '</div>' +
      '<div class="page-actions">' + (actionsHtml || '') + '</div>' +
      '</div>';
  }

  function refreshButtonHtml() {
    return '<button type="button" class="button" data-action="refresh">Refresh</button>';
  }

  function backLinkHtml(href, label) {
    return '<nav class="breadcrumb" aria-label="Breadcrumb"><a href="' + esc(href) + '">&larr; ' + esc(label) + '</a></nav>';
  }

  // ---------------------------------------------------------------------------
  // Router
  // ---------------------------------------------------------------------------

  function parseHash() {
    var raw = window.location.hash || '#/overview';
    var hash = raw.charAt(0) === '#' ? raw.slice(1) : raw;
    if (!hash || hash === '/') hash = '/overview';
    var queryIndex = hash.indexOf('?');
    var pathPart = queryIndex >= 0 ? hash.slice(0, queryIndex) : hash;
    var query = new URLSearchParams(queryIndex >= 0 ? hash.slice(queryIndex + 1) : '');
    var parts = pathPart.split('/').filter(function (part) {
      return part.length > 0;
    }).map(function (part) {
      try {
        return decodeURIComponent(part);
      } catch (error) {
        return part;
      }
    });
    return { parts: parts, query: query };
  }

  function setActiveNav(route) {
    var name = route.parts[0] || 'overview';
    var links = document.querySelectorAll('.nav-link');
    Array.prototype.forEach.call(links, function (link) {
      var active = link.getAttribute('data-nav') === name;
      link.classList.toggle('active', active);
      if (active) link.setAttribute('aria-current', 'page');
      else link.removeAttribute('aria-current');
    });
  }

  async function renderRoute(options) {
    var opts = options || {};
    var seq = ++state.seq;
    var route = parseHash();
    var currentScroll = window.scrollY || 0;
    setActiveNav(route);
    if (!opts.preserveScroll) {
      window.scrollTo(0, 0);
    }
    app.innerHTML = '<p class="loading" role="status">Loading...</p>';
    var name = route.parts[0] || 'overview';
    if (name !== 'overview' && name !== 'verify') {
      refreshNavGapCount();
    }
    try {
      await dispatch(route, seq);
      if (!isCurrent(seq)) return;
      if (opts.preserveScroll) window.scrollTo(0, currentScroll);
    } catch (error) {
      if (!isCurrent(seq)) return;
      renderErrorPage(error, route);
    }
  }

  function reloadView(options) {
    return renderRoute(options || { preserveScroll: true });
  }

  async function dispatch(route, seq) {
    var name = route.parts[0] || 'overview';
    if (name === 'overview') {
      if (route.parts.length > 1) throw new ApiError(404, 'NOT_FOUND', 'View not found.');
      return renderOverview(seq);
    }
    if (name === 'rules') {
      if (route.parts[1]) return renderRuleDetail(route, seq);
      return renderRulesList(route, seq);
    }
    if (name === 'ingresses') {
      if (route.parts[1]) return renderIngressDetail(route, seq);
      return renderIngressList(seq);
    }
    if (name === 'inbox') {
      if (route.parts[1]) return renderInboxDetail(route, seq);
      return renderInboxList(route, seq);
    }
    if (name === 'decisions') {
      if (route.parts[1]) return renderDecisionDetail(route, seq);
      return renderDecisionsList(seq);
    }
    if (name === 'files') {
      return renderFiles(route, seq);
    }
    if (name === 'verify') {
      if (route.parts.length > 1) throw new ApiError(404, 'NOT_FOUND', 'View not found.');
      return renderVerify(seq);
    }
    if (name === 'comments') {
      return renderCommentsList(route, seq);
    }
    throw new ApiError(404, 'NOT_FOUND', 'View not found: ' + name);
  }

  // ---------------------------------------------------------------------------
  // Overview view
  // ---------------------------------------------------------------------------

  async function renderOverview(seq) {
    var results = await Promise.all([
      api('/api/overview'),
      api(withQuery('/api/inbox', { blocking: 'true', status: 'open' })).then(function (items) {
        return { items: items };
      }).catch(function (error) {
        return { error: error };
      })
    ]);
    if (!isCurrent(seq)) return;
    var overview = results[0] || {};
    var inboxResult = results[1] || {};
    var rules = overview.rules || {};
    var inbox = overview.inbox || {};
    var decisions = overview.decisions || {};
    var verification = overview.verification || {};
    var comments = overview.comments || {};
    updateGapCount(verification);

    var totalRules = Number(rules.total) || 0;
    var validatedRules = Number(rules.validated) || 0;
    var pct = totalRules > 0 ? Math.min(100, Math.max(0, Math.round((validatedRules / totalRules) * 100))) : 0;
    var gaps = gapTotal(verification);

    var blockingHtml;
    if (inboxResult.error) {
      blockingHtml = '<div id="overview-inbox-error"></div>';
    } else {
      var blockingItems = (Array.isArray(inboxResult.items) ? inboxResult.items : []).filter(function (item) {
        return item && item.blocking && item.status === 'open';
      });
      if (!blockingItems.length) {
        blockingHtml = '<p class="empty-state">No open blocking inbox items.</p>';
      } else {
        blockingHtml = '<ul class="entry-list">' + blockingItems.map(function (item) {
          return '<li class="entry">' +
            '<p class="entry-title"><a href="#/inbox/' + esc(encodeURIComponent(item.id)) + '">' + esc(item.id) + '</a> ' + esc(item.title || '') + '</p>' +
            '<p class="entry-meta">' + inboxStatusBadge(item.status) + ' ' + kindBadge(item.kind) + ' ' +
              blockingBadge(item.blocking) + ' assigned to ' + esc(item.assigned_to || '') + '</p>' +
            '</li>';
        }).join('') + '</ul>';
      }
    }

    var html = pageHeaderHtml('Overview', 'Repository state from the local API.', refreshButtonHtml()) +
      '<div class="stack">' +
        '<section class="stats-grid" aria-label="Repository counts">' +
          '<div class="stat-card"><h2>Domains</h2><p class="stat-value">' + esc(overview.domains != null ? overview.domains : 0) + '</p>' +
            '<ul class="stat-list"><li>Ingress points: <strong>' + esc(overview.ingress != null ? overview.ingress : 0) + '</strong></li></ul></div>' +
          '<div class="stat-card"><h2>Rules</h2><p class="stat-value">' + esc(rules.total != null ? rules.total : 0) + '</p>' +
            '<ul class="stat-list">' +
              '<li>Validated: <strong>' + esc(rules.validated != null ? rules.validated : 0) + '</strong></li>' +
              '<li>Draft: <strong>' + esc(rules.draft != null ? rules.draft : 0) + '</strong></li>' +
              '<li>Deprecated: <strong>' + esc(rules.deprecated != null ? rules.deprecated : 0) + '</strong></li>' +
            '</ul></div>' +
          '<div class="stat-card"><h2>Inbox</h2><p class="stat-value">' + esc(inbox.open != null ? inbox.open : 0) + ' open</p>' +
            '<ul class="stat-list">' +
              '<li>Total: <strong>' + esc(inbox.total != null ? inbox.total : 0) + '</strong></li>' +
              '<li>Answered: <strong>' + esc(inbox.answered != null ? inbox.answered : 0) + '</strong></li>' +
              '<li>Blocking: <strong>' + esc(inbox.blocking != null ? inbox.blocking : 0) + '</strong></li>' +
            '</ul></div>' +
          '<div class="stat-card"><h2>Decisions</h2><p class="stat-value">' + esc(decisions.total != null ? decisions.total : 0) + '</p>' +
            '<ul class="stat-list">' +
              '<li>Proposed: <strong>' + esc(decisions.proposed != null ? decisions.proposed : 0) + '</strong></li>' +
              '<li>Accepted: <strong>' + esc(decisions.accepted != null ? decisions.accepted : 0) + '</strong></li>' +
              '<li>Rejected: <strong>' + esc(decisions.rejected != null ? decisions.rejected : 0) + '</strong></li>' +
              '<li>Superseded: <strong>' + esc(decisions.superseded != null ? decisions.superseded : 0) + '</strong></li>' +
              '<li>Draft: <strong>' + esc(decisions.draft != null ? decisions.draft : 0) + '</strong></li>' +
            '</ul></div>' +
          '<div class="stat-card"><h2>Verification gaps</h2><p class="stat-value">' + esc(gaps) + '</p>' +
            '<ul class="stat-list">' +
              '<li>Stale: <strong>' + esc(verification.stale != null ? verification.stale : 0) + '</strong></li>' +
              '<li>Missing: <strong>' + esc(verification.missing != null ? verification.missing : 0) + '</strong></li>' +
              '<li>Unknown: <strong>' + esc(verification.unknown != null ? verification.unknown : 0) + '</strong></li>' +
              '<li>Malformed: <strong>' + esc(verification.malformed != null ? verification.malformed : 0) + '</strong></li>' +
              '<li>Orphans: <strong>' + esc(verification.orphans != null ? verification.orphans : 0) + '</strong></li>' +
              '<li>Deprecated: <strong>' + esc(verification.deprecated != null ? verification.deprecated : 0) + '</strong></li>' +
            '</ul>' +
            '<p class="small"><a href="#/verify">Open verification view</a></p></div>' +
          '<div class="stat-card"><h2>Comments</h2><p class="stat-value">' + esc(comments.open != null ? comments.open : 0) + ' open</p>' +
            '<ul class="stat-list">' +
              '<li>Total: <strong>' + esc(comments.total != null ? comments.total : 0) + '</strong></li>' +
              '<li>Resolved: <strong>' + esc(comments.resolved != null ? comments.resolved : 0) + '</strong></li>' +
            '</ul>' +
            '<p class="small"><a href="#/comments">Open comments view</a></p></div>' +
        '</section>' +
        '<section class="card">' +
          '<h2>Validation progress</h2>' +
          '<div class="progress" role="progressbar" aria-valuemin="0" aria-valuemax="100" aria-valuenow="' + esc(pct) +
            '" aria-label="Validated rules"><div class="progress-bar" style="width:' + esc(pct) + '%"></div></div>' +
          '<div class="progress-label"><span>' + esc(validatedRules) + ' of ' + esc(totalRules) + ' rules validated</span>' +
            '<span>' + esc(pct) + '%</span></div>' +
        '</section>' +
        '<section class="card">' +
          '<div class="card-header"><h2>Open blocking inbox items</h2>' +
            '<a href="#/inbox?status=open&amp;blocking=true">View inbox</a></div>' +
          blockingHtml +
        '</section>' +
      '</div>';

    app.innerHTML = html;
    bindRefreshButtons();
    if (inboxResult.error) {
      var inboxError = document.getElementById('overview-inbox-error');
      if (inboxError) showErrorIn(inboxError, inboxResult.error, 'Could not load open blocking inbox items.');
    }
  }

  // ---------------------------------------------------------------------------
  // Rules list view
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

    var initialFilter = route.query.get('filter') || '';
    var initialDomain = route.query.get('domain') || '';
    var initialStatus = (route.query.get('status') || '').toLowerCase();
    if (domains.indexOf(initialDomain) === -1) initialDomain = '';
    if (['', 'validated', 'draft', 'deprecated'].indexOf(initialStatus) === -1) initialStatus = '';

    var domainOptions = '<option value="">All domains</option>' + domains.map(function (domain) {
      return '<option value="' + esc(domain) + '"' + (domain === initialDomain ? ' selected' : '') + '>' +
        esc(domain) + '</option>';
    }).join('');
    var statusLabels = { '': 'All statuses', validated: 'Validated', draft: 'Draft', deprecated: 'Deprecated' };
    var statusOptions = ['', 'validated', 'draft', 'deprecated'].map(function (value) {
      return '<option value="' + esc(value) + '"' + (value === initialStatus ? ' selected' : '') + '>' +
        esc(statusLabels[value]) + '</option>';
    }).join('');

    function rulesTableHtml(items) {
      if (!items.length) {
        return '<p class="empty-state">' + (list.length ? 'No rules match the filters.' : 'No rules in the repository.') + '</p>';
      }
      var rows = items.map(function (rule) {
        var href = '#/rules/' + encodeURIComponent(rule.id);
        return '<tr>' +
          '<td class="id-cell"><a href="' + esc(href) + '">' + esc(rule.id) + '</a> ' + blockingBadge(rule.blocking) + '</td>' +
          '<td><a href="' + esc(href) + '">' + esc(rule.title || '') + '</a></td>' +
          '<td>' + esc(rule.domain || '') + '</td>' +
          '<td>' + ruleStatusBadge(rule) + '</td>' +
          '<td class="nowrap">' + esc(rule.rev != null ? rule.rev : '') + '</td>' +
          '</tr>';
      }).join('');
      return '<div class="table-wrap"><table class="data-table">' +
        '<caption>' + esc(items.length) + ' of ' + esc(list.length) + ' rules</caption>' +
        '<thead><tr><th scope="col">Identifier</th><th scope="col">Title</th><th scope="col">Domain</th>' +
        '<th scope="col">Status</th><th scope="col">Rev</th></tr></thead>' +
        '<tbody>' + rows + '</tbody></table></div>';
    }

    function currentFilters() {
      var filterInput = document.getElementById('rules-filter');
      var domainSelect = document.getElementById('rules-domain');
      var statusSelect = document.getElementById('rules-status');
      return {
        rawFilter: filterInput ? filterInput.value.trim() : '',
        filter: filterInput ? filterInput.value.trim().toLowerCase() : '',
        domain: domainSelect ? domainSelect.value : '',
        status: statusSelect ? statusSelect.value : ''
      };
    }

    function filteredRules() {
      var filters = currentFilters();
      return list.filter(function (rule) {
        if (filters.domain && rule.domain !== filters.domain) return false;
        if (filters.status && String(rule.status || '').toLowerCase() !== filters.status) return false;
        if (filters.filter) {
          var haystack = (String(rule.id || '') + ' ' + String(rule.title || '') + ' ' + String(rule.domain || '')).toLowerCase();
          if (haystack.indexOf(filters.filter) === -1) return false;
        }
        return true;
      });
    }

    function applyFilters() {
      var results = document.getElementById('rules-results');
      var filters = currentFilters();
      if (results) results.innerHTML = rulesTableHtml(filteredRules());
      writeHashQuery('/rules', { filter: filters.rawFilter, domain: filters.domain, status: filters.status });
    }

    var html = pageHeaderHtml('Rules', esc(list.length) + ' rules in the referential', refreshButtonHtml()) +
      '<div class="stack">' +
        '<section class="card">' +
          '<div class="filter-bar">' +
            '<div class="field"><label for="rules-filter">Search</label>' +
              '<input type="search" id="rules-filter" value="' + esc(initialFilter) + '" placeholder="Identifier or title"></div>' +
            '<div class="field"><label for="rules-domain">Domain</label>' +
              '<select id="rules-domain">' + domainOptions + '</select></div>' +
            '<div class="field"><label for="rules-status">Status</label>' +
              '<select id="rules-status">' + statusOptions + '</select></div>' +
            '<div class="field"><button type="button" class="button" id="rules-reset">Reset</button></div>' +
          '</div>' +
          '<div id="rules-results"></div>' +
        '</section>' +
      '</div>';

    app.innerHTML = html;
    var resultsEl = document.getElementById('rules-results');
    if (resultsEl) resultsEl.innerHTML = rulesTableHtml(filteredRules());
    var filterInput = document.getElementById('rules-filter');
    var domainSelect = document.getElementById('rules-domain');
    var statusSelect = document.getElementById('rules-status');
    var resetButton = document.getElementById('rules-reset');
    if (filterInput) filterInput.addEventListener('input', applyFilters);
    if (domainSelect) domainSelect.addEventListener('change', applyFilters);
    if (statusSelect) statusSelect.addEventListener('change', applyFilters);
    if (resetButton) {
      resetButton.addEventListener('click', function () {
        if (filterInput) filterInput.value = '';
        if (domainSelect) domainSelect.value = '';
        if (statusSelect) statusSelect.value = '';
        applyFilters();
      });
    }
    bindRefreshButtons();
  }

  // ---------------------------------------------------------------------------
  // Rule detail view
  // ---------------------------------------------------------------------------

  function verifyChipsHtml(verify) {
    if (!Array.isArray(verify) || !verify.length) return '';
    return '<p class="small"><strong>Verify:</strong> ' + verify.map(function (value) {
      return '<span class="chip">' + esc(value) + '</span>';
    }).join(' ') + '</p>';
  }

  function linksListHtml(links) {
    var list = Array.isArray(links) ? links : [];
    if (!list.length) return '<p class="empty-state">No links.</p>';
    return '<ul class="entry-list">' + list.map(function (link) {
      return '<li class="entry"><p class="entry-title">' + documentLink(link.target) + '</p>' +
        '<p class="entry-meta">' + esc(link.type || '') + '</p></li>';
    }).join('') + '</ul>';
  }

  function blockingRefsCardHtml(refs) {
    var list = Array.isArray(refs) ? refs : [];
    if (!list.length) return '';
    return '<section class="card"><h2>Blocking inbox items</h2>' +
      '<ul class="entry-list">' + list.map(function (ref) {
        return '<li class="entry">' +
          '<p class="entry-title"><a href="#/inbox/' + esc(encodeURIComponent(ref.id)) + '">' +
            esc(ref.id) + '</a> ' + esc(ref.title || '') + '</p>' +
          '<p class="entry-meta">' + inboxStatusBadge(ref.status) + ' ' + blockingBadge(ref.blocking) + '</p>' +
          '</li>';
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

    var invariantHtml = invariants.length
      ? '<ul class="entry-list">' + invariants.map(function (inv) {
          return '<li class="entry"><p class="entry-title">' + esc(inv.id) + '</p>' +
            '<p class="pre-wrap">' + highlightTerms(inv.text || '', terms) + '</p></li>';
        }).join('') + '</ul>'
      : '<p class="empty-state">No invariants.</p>';

    var scenarioHtml = scenarios.length
      ? '<ul class="entry-list">' + scenarios.map(function (sc) {
          return '<li class="entry"><p class="entry-title">' + esc(sc.id) + '</p>' +
            '<dl class="kv">' +
              '<dt>Given</dt><dd class="pre-wrap">' + highlightTerms(sc.given || '', terms) + '</dd>' +
              '<dt>When</dt><dd class="pre-wrap">' + highlightTerms(sc.when || '', terms) + '</dd>' +
              '<dt>Then</dt><dd class="pre-wrap">' + highlightTerms(sc.then || '', terms) + '</dd>' +
            '</dl>' + verifyChipsHtml(sc.verify) + '</li>';
        }).join('') + '</ul>'
      : '<p class="empty-state">No scenarios.</p>';

    var errorHtml = errors.length
      ? '<ul class="entry-list">' + errors.map(function (err) {
          return '<li class="entry"><p class="entry-title">' + esc(err.id) + '</p>' +
            '<dl class="kv">' +
              '<dt>When</dt><dd class="pre-wrap">' + highlightTerms(err.when || '', terms) + '</dd>' +
              '<dt>Response</dt><dd class="pre-wrap">' + highlightTerms(err.response || '', terms) + '</dd>' +
            '</dl>' + verifyChipsHtml(err.verify) + '</li>';
        }).join('') + '</ul>'
      : '<p class="empty-state">No error cases.</p>';

    var unitHashKeys = rule.unit_hashes ? Object.keys(rule.unit_hashes).sort() : [];
    var unitHashesHtml = unitHashKeys.map(function (key) {
      return '<dt>' + esc(key) + '</dt><dd class="mono break">' + esc(rule.unit_hashes[key]) + '</dd>';
    }).join('');

    var subtitle = esc(rule.id) + ' &middot; domain ' + esc(rule.domain || '') + ' &middot; rev ' + esc(rule.rev) +
      ' ' + ruleStatusBadge(rule) + ' ' + blockingBadge(hasBlocking);

    var html = backLinkHtml('#/rules', 'Rules') +
      pageHeaderHtml(rule.title || rule.id, subtitle, refreshButtonHtml()) +
      '<div class="stack">' +
        blockingRefsCardHtml(blocking) +
        '<section class="card">' +
          '<h2>Statement</h2>' +
          '<p class="pre-wrap">' + highlightTerms(rule.statement || '', terms) + '</p>' +
          '<h3 class="section-title">Glossary terms</h3>' +
          termsListHtml(terms) +
        '</section>' +
        '<section class="card"><h2>Metadata</h2><dl class="kv">' +
          '<dt>Status</dt><dd>' + ruleStatusBadge(rule) + '</dd>' +
          '<dt>Revision</dt><dd>' + esc(rule.rev != null ? rule.rev : '') + '</dd>' +
          '<dt>Semantic hash</dt><dd class="mono break">' + esc(rule.semantic_hash || '') + '</dd>' +
          '<dt>Validated hash</dt><dd class="mono break">' + esc(rule.validated_hash || 'Not validated') + '</dd>' +
          '<dt>Glossary hash</dt><dd class="mono break">' + esc(rule.glossary_hash || 'Not recorded') + '</dd>' +
          unitHashesHtml +
        '</dl></section>' +
        '<section class="card"><h2>Invariants</h2>' + invariantHtml + '</section>' +
        '<section class="card"><h2>Scenarios</h2>' + scenarioHtml + '</section>' +
        '<section class="card"><h2>Errors</h2>' + errorHtml + '</section>' +
        '<section class="card"><h2>Links</h2>' + linksListHtml(links) + '</section>' +
        '<section class="card"><h2>Interaction diagram</h2>' +
          (rule.interaction
            ? '<pre class="diagram">' + esc(rule.interaction) + '</pre>'
            : '<p class="empty-state">No interaction diagram.</p>') +
        '</section>' +
        '<section class="card">' +
          '<div class="card-header"><h2>Verification</h2><a href="#/verify">Verification view</a></div>' +
          verificationDocumentHtml(rule.verification) +
        '</section>' +
        '<section class="card">' +
          '<h2>Review actions</h2>' +
          '<p class="muted small">Validate and reject actions need human confirmation and the terminal review token.</p>' +
          '<div class="form-actions">' +
            '<button type="button" class="button button-primary" id="rule-validate-button">Validate rule</button>' +
            '<button type="button" class="button button-danger" id="rule-reject-button">Reject rule</button>' +
          '</div>' +
          '<div id="review-feedback" class="form-feedback"></div>' +
        '</section>' +
        commentsCardHtml(rule.id, rule.comments, null) +
      '</div>';

    app.innerHTML = html;
    bindRefreshButtons();
    setupCommentsPanel(rule.id, null);
    bindRuleReviewActions(rule);
  }

  function bindRuleReviewActions(rule) {
    var validateButton = document.getElementById('rule-validate-button');
    var rejectButton = document.getElementById('rule-reject-button');
    var feedback = document.getElementById('review-feedback');
    if (!validateButton || !rejectButton) return;

    validateButton.addEventListener('click', async function () {
      var confirmed = await askConfirm({
        title: 'Validate rule ' + rule.id,
        message: 'Record human validation for ' + rule.id +
          '? The current semantic hash becomes the validated hash.',
        confirmText: 'Validate rule'
      });
      if (!confirmed) return;
      clearFeedback(feedback);
      validateButton.disabled = true;
      rejectButton.disabled = true;
      try {
        var outcome = await performReview(function (token) {
          return api('/api/rules/' + encodeURIComponent(rule.id) + '/validate', {
            method: 'POST',
            body: {},
            token: token
          });
        });
        if (outcome.cancelled) {
          validateButton.disabled = false;
          rejectButton.disabled = false;
          return;
        }
        showToast('Rule ' + rule.id + ' validated.', 'success');
        await reloadView({ preserveScroll: true });
      } catch (error) {
        showErrorIn(feedback, error, 'Validation failed.');
        validateButton.disabled = false;
        rejectButton.disabled = false;
      }
    });

    rejectButton.addEventListener('click', async function () {
      var reason = await askReason({
        title: 'Reject rule ' + rule.id,
        message: 'A rejection returns the rule to draft and adds the reason as an open comment.',
        confirmText: 'Reject rule',
        label: 'Rejection reason',
        danger: true
      });
      if (!reason) return;
      clearFeedback(feedback);
      validateButton.disabled = true;
      rejectButton.disabled = true;
      try {
        var outcome = await performReview(function (token) {
          return api('/api/rules/' + encodeURIComponent(rule.id) + '/reject', {
            method: 'POST',
            body: { reason: reason },
            token: token
          });
        });
        if (outcome.cancelled) {
          validateButton.disabled = false;
          rejectButton.disabled = false;
          return;
        }
        showToast('Rule ' + rule.id + ' rejected.', 'success');
        await reloadView({ preserveScroll: true });
      } catch (error) {
        showErrorIn(feedback, error, 'Rejection failed.');
        validateButton.disabled = false;
        rejectButton.disabled = false;
      }
    });
  }

  // ---------------------------------------------------------------------------
  // Ingress views
  // ---------------------------------------------------------------------------

  function errorRefHtml(ref) {
    var value = String(ref == null ? '' : ref);
    var match = /^([A-Z]{2,4}-[A-Z]{2,6}-\d{3})(\..+)?$/.exec(value);
    if (match) {
      return '<a class="mono" href="#/rules/' + esc(encodeURIComponent(match[1])) + '">' + esc(value) + '</a>';
    }
    return '<span class="mono">' + esc(value) + '</span>';
  }

  async function renderIngressList(seq) {
    var ingresses = await api('/api/ingresses');
    if (!isCurrent(seq)) return;
    var list = Array.isArray(ingresses) ? ingresses : [];
    var content;
    if (!list.length) {
      content = '<p class="empty-state">No ingress points in the repository.</p>';
    } else {
      var rows = list.map(function (ing) {
        var href = '#/ingresses/' + encodeURIComponent(ing.id);
        return '<tr>' +
          '<td class="id-cell"><a href="' + esc(href) + '">' + esc(ing.id) + '</a></td>' +
          '<td>' + esc(ing.domain || '') + '</td>' +
          '<td>' + esc(ing.kind || '') + '</td>' +
          '<td class="break">' + esc(ing.operation || '') + '</td>' +
          '<td>' + esc(ing.actor || '') + '</td>' +
          '</tr>';
      }).join('');
      content = '<div class="table-wrap"><table class="data-table">' +
        '<caption>' + esc(list.length) + ' ingress points</caption>' +
        '<thead><tr><th scope="col">Identifier</th><th scope="col">Domain</th><th scope="col">Kind</th>' +
        '<th scope="col">Operation</th><th scope="col">Actor</th></tr></thead>' +
        '<tbody>' + rows + '</tbody></table></div>';
    }
    app.innerHTML = pageHeaderHtml('Ingress', esc(list.length) + ' ingress points', refreshButtonHtml()) +
      '<div class="stack"><section class="card"><h2>Ingress points</h2>' + content + '</section></div>';
    bindRefreshButtons();
  }

  function linkListHtml(ids) {
    var list = Array.isArray(ids) ? ids : [];
    if (!list.length) return '<p class="empty-state">No linked documents.</p>';
    return '<ul class="plain-list">' + list.map(function (id) {
      return '<li>' + documentLink(id) + '</li>';
    }).join('') + '</ul>';
  }

  async function renderIngressDetail(route, seq) {
    var id = route.parts[1];
    var ing = await api('/api/ingresses/' + encodeURIComponent(id));
    if (!isCurrent(seq)) return;
    var rules = Array.isArray(ing.rules) ? ing.rules : [];
    var authorization = Array.isArray(ing.authorization) ? ing.authorization : [];
    var errors = Array.isArray(ing.errors) ? ing.errors : [];

    var errorsHtml = errors.length
      ? '<ul class="plain-list">' + errors.map(function (err) {
          return '<li>' + errorRefHtml(err) + '</li>';
        }).join('') + '</ul>'
      : '<p class="empty-state">No error references.</p>';

    var subtitle = 'Identifier ' + esc(ing.id) + ' &middot; domain ' + esc(ing.domain || '') +
      ' &middot; ' + esc(ing.kind || '');

    var html = backLinkHtml('#/ingresses', 'Ingress') +
      pageHeaderHtml(ing.operation || ing.id, subtitle, refreshButtonHtml()) +
      '<div class="stack">' +
        '<section class="card"><h2>Metadata</h2><dl class="kv">' +
          '<dt>Identifier</dt><dd class="mono">' + esc(ing.id) + '</dd>' +
          '<dt>Domain</dt><dd>' + esc(ing.domain || '') + '</dd>' +
          '<dt>Kind</dt><dd>' + esc(ing.kind || '') + '</dd>' +
          '<dt>Operation</dt><dd class="break">' + esc(ing.operation || '') + '</dd>' +
          '<dt>Actor</dt><dd>' + esc(ing.actor || '') + '</dd>' +
          '<dt>Semantic hash</dt><dd class="mono break">' + esc(ing.semantic_hash || '') + '</dd>' +
        '</dl></section>' +
        '<section class="card"><h2>Rules</h2>' + linkListHtml(rules) + '</section>' +
        '<section class="card"><h2>Authorization</h2>' + linkListHtml(authorization) + '</section>' +
        '<section class="card"><h2>Errors</h2>' + errorsHtml + '</section>' +
        '<section class="card">' +
          '<div class="card-header"><h2>Verification</h2><a href="#/verify">Verification view</a></div>' +
          verificationDocumentHtml(ing.verification) +
        '</section>' +
        commentsCardHtml(ing.id, ing.comments, null) +
      '</div>';

    app.innerHTML = html;
    bindRefreshButtons();
    setupCommentsPanel(ing.id, null);
  }

  // ---------------------------------------------------------------------------
  // Inbox views
  // ---------------------------------------------------------------------------

  function inboxTableHtml(items) {
    var list = Array.isArray(items) ? items : [];
    if (!list.length) {
      return '<p class="empty-state">No inbox items match the current filters.</p>';
    }
    var rows = list.map(function (item) {
      var href = '#/inbox/' + encodeURIComponent(item.id);
      return '<tr>' +
        '<td class="id-cell"><a href="' + esc(href) + '">' + esc(item.id) + '</a> ' + blockingBadge(item.blocking) + '</td>' +
        '<td><a href="' + esc(href) + '">' + esc(item.title || '') + '</a></td>' +
        '<td>' + esc(item.kind || '') + '</td>' +
        '<td>' + inboxStatusBadge(item.status) + '</td>' +
        '<td>' + esc(item.assigned_to || '') + '</td>' +
        '<td>' + esc(item.severity || '\u2014') + '</td>' +
        '</tr>';
    }).join('');
    return '<div class="table-wrap"><table class="data-table">' +
      '<caption>' + esc(list.length) + ' inbox items</caption>' +
      '<thead><tr><th scope="col">Identifier</th><th scope="col">Title</th><th scope="col">Kind</th>' +
      '<th scope="col">Status</th><th scope="col">Assigned</th><th scope="col">Severity</th></tr></thead>' +
      '<tbody>' + rows + '</tbody></table></div>';
  }

  function optionsHtml(values, labels, selected) {
    return values.map(function (value) {
      return '<option value="' + esc(value) + '"' + (String(value) === String(selected) ? ' selected' : '') + '>' +
        esc(labels[value]) + '</option>';
    }).join('');
  }

  async function renderInboxList(route, seq) {
    var statusValues = ['', 'open', 'answered', 'resolved', 'wontfix'];
    var statusLabels = { '': 'All statuses', open: 'Open', answered: 'Answered', resolved: 'Resolved', wontfix: 'Wontfix' };
    var assignedValues = ['', 'human', 'agent'];
    var assignedLabels = { '': 'All owners', human: 'Human', agent: 'Agent' };
    var blockingValues = ['', 'true', 'false'];
    var blockingLabels = { '': 'All items', true: 'Blocking only', false: 'Non-blocking only' };

    var initialStatus = route.query.get('status') || '';
    if (statusValues.indexOf(initialStatus) === -1) initialStatus = '';
    var initialAssigned = route.query.get('assigned') || '';
    if (assignedValues.indexOf(initialAssigned) === -1) initialAssigned = '';
    var initialBlocking = route.query.get('blocking') || '';
    if (blockingValues.indexOf(initialBlocking) === -1) initialBlocking = '';

    var initialParams = { status: initialStatus, assigned: initialAssigned, blocking: initialBlocking };
    var items = await api(withQuery('/api/inbox', initialParams));
    if (!isCurrent(seq)) return;

    var kindLabels = {
      question: 'question',
      missing_rule: 'missing_rule',
      contradiction: 'contradiction',
      change_request: 'change_request',
      suspect_link: 'suspect_link'
    };

    var html = pageHeaderHtml('Inbox', 'Review questions, contradictions and change requests.', refreshButtonHtml()) +
      '<div class="stack">' +
        '<section class="card">' +
          '<h2>Open a new inbox item</h2>' +
          '<form class="form" id="inbox-open-form" novalidate>' +
            '<div class="form-grid">' +
              '<div class="field"><label for="inbox-new-kind">Kind</label>' +
                '<select id="inbox-new-kind" name="kind">' +
                  optionsHtml(Object.keys(kindLabels), kindLabels, 'question') +
                '</select></div>' +
              '<div class="field"><label for="inbox-new-assigned">Assigned owner</label>' +
                '<select id="inbox-new-assigned" name="assigned_to">' +
                  optionsHtml(['human', 'agent'], { human: 'human', agent: 'agent' }, 'human') +
                '</select></div>' +
            '</div>' +
            '<div class="field"><label for="inbox-new-title">Title</label>' +
              '<input type="text" id="inbox-new-title" name="title" required maxlength="200"></div>' +
            '<div class="field"><label for="inbox-new-target">Target document identifiers</label>' +
              '<input type="text" id="inbox-new-target" name="target" required placeholder="For example: MDL-ID-001, ADR-0004">' +
              '<span class="field-hint">Separate multiple identifiers with commas or spaces.</span></div>' +
            '<div class="checkbox-field">' +
              '<input type="checkbox" id="inbox-new-blocking" name="blocking">' +
              '<label for="inbox-new-blocking">Blocking item</label>' +
            '</div>' +
            '<div class="field"><label for="inbox-new-text">Text</label>' +
              '<textarea id="inbox-new-text" name="text" rows="3" placeholder="Describe the question or request."></textarea></div>' +
            '<div class="form-feedback" id="inbox-open-feedback"></div>' +
            '<div class="form-actions"><button type="submit" class="button button-primary">Open item</button></div>' +
          '</form>' +
        '</section>' +
        '<section class="card">' +
          '<h2>Inbox items</h2>' +
          '<div class="filter-bar" role="group" aria-label="Inbox filters">' +
            '<div class="field"><label for="inbox-filter-status">Status</label>' +
              '<select id="inbox-filter-status">' + optionsHtml(statusValues, statusLabels, initialStatus) + '</select></div>' +
            '<div class="field"><label for="inbox-filter-assigned">Assigned owner</label>' +
              '<select id="inbox-filter-assigned">' + optionsHtml(assignedValues, assignedLabels, initialAssigned) + '</select></div>' +
            '<div class="field"><label for="inbox-filter-blocking">Blocking</label>' +
              '<select id="inbox-filter-blocking">' + optionsHtml(blockingValues, blockingLabels, initialBlocking) + '</select></div>' +
          '</div>' +
          '<div id="inbox-results">' + inboxTableHtml(items) + '</div>' +
        '</section>' +
      '</div>';

    app.innerHTML = html;
    bindRefreshButtons();

    var resultsEl = document.getElementById('inbox-results');
    var statusSelect = document.getElementById('inbox-filter-status');
    var assignedSelect = document.getElementById('inbox-filter-assigned');
    var blockingSelect = document.getElementById('inbox-filter-blocking');

    async function refreshList() {
      var params = {
        status: statusSelect ? statusSelect.value : '',
        assigned: assignedSelect ? assignedSelect.value : '',
        blocking: blockingSelect ? blockingSelect.value : ''
      };
      writeHashQuery('/inbox', params);
      if (!resultsEl) return;
      resultsEl.innerHTML = '<p class="loading" role="status">Loading...</p>';
      try {
        var fresh = await api(withQuery('/api/inbox', params));
        if (!resultsEl.isConnected) return;
        resultsEl.innerHTML = inboxTableHtml(fresh);
      } catch (error) {
        if (!resultsEl.isConnected) return;
        resultsEl.innerHTML = '<div id="inbox-list-error"></div>';
        var errorEl = document.getElementById('inbox-list-error');
        if (errorEl) showErrorIn(errorEl, error, 'Could not load inbox items.');
      }
    }

    [statusSelect, assignedSelect, blockingSelect].forEach(function (select) {
      if (select) select.addEventListener('change', refreshList);
    });

    var openForm = document.getElementById('inbox-open-form');
    if (openForm) {
      openForm.addEventListener('submit', async function (event) {
        event.preventDefault();
        var kindSelect = document.getElementById('inbox-new-kind');
        var titleInput = document.getElementById('inbox-new-title');
        var targetInput = document.getElementById('inbox-new-target');
        var blockingInput = document.getElementById('inbox-new-blocking');
        var assignedSelectNew = document.getElementById('inbox-new-assigned');
        var textInput = document.getElementById('inbox-new-text');
        var feedback = document.getElementById('inbox-open-feedback');
        var title = titleInput ? titleInput.value.trim() : '';
        var targets = targetInput
          ? targetInput.value.split(/[\s,]+/).map(function (part) { return part.trim(); }).filter(Boolean)
          : [];
        clearFeedback(feedback);
        if (!title) {
          showErrorIn(feedback, { message: 'A title is required for a new inbox item.' });
          if (titleInput) titleInput.focus();
          return;
        }
        if (!targets.length) {
          showErrorIn(feedback, { message: 'At least one target document identifier is required.' });
          if (targetInput) targetInput.focus();
          return;
        }
        var button = openForm.querySelector('button[type="submit"]');
        if (button) button.disabled = true;
        try {
          var created = await api('/api/inbox', {
            method: 'POST',
            body: {
              kind: kindSelect ? kindSelect.value : 'question',
              target: targets,
              blocking: blockingInput ? blockingInput.checked : false,
              assigned_to: assignedSelectNew ? assignedSelectNew.value : 'human',
              opened_by: 'human',
              title: title,
              text: textInput ? textInput.value : ''
            }
          });
          showToast('Inbox item ' + created.id + ' opened.', 'success');
          window.location.hash = '#/inbox/' + encodeURIComponent(created.id);
        } catch (error) {
          showErrorIn(feedback, error, 'Could not open inbox item.');
          if (button) button.disabled = false;
        }
      });
    }
  }

  function isClosedInbox(item) {
    return item && (item.status === 'resolved' || item.status === 'wontfix');
  }

  async function renderInboxDetail(route, seq) {
    var id = route.parts[1];
    var itemPromise = api('/api/inbox/' + encodeURIComponent(id));
    var commentsPromise = api(withQuery('/api/comments', { target: id })).then(function (comments) {
      return { ok: true, items: comments };
    }).catch(function (error) {
      return { ok: false, error: error };
    });
    var results = await Promise.all([itemPromise, commentsPromise]);
    if (!isCurrent(seq)) return;
    var item = results[0];
    var commentsResult = results[1];
    var closed = isClosedInbox(item);
    var disabledAttr = closed ? ' disabled' : '';

    var targets = Array.isArray(item.target) ? item.target : [];
    var targetsHtml = targets.length
      ? '<ul class="plain-list">' + targets.map(function (target) {
          return '<li>' + documentLink(target) + '</li>';
        }).join('') + '</ul>'
      : '<p class="empty-state">No targets.</p>';

    var evidence = Array.isArray(item.evidence) ? item.evidence : [];
    var evidenceHtml = evidence.length
      ? '<ul class="plain-list">' + evidence.map(function (entry) {
          return '<li>' + esc(entry) + '</li>';
        }).join('') + '</ul>'
      : '<p class="empty-state">No evidence.</p>';

    var options = Array.isArray(item.options) ? item.options : [];
    var optionsListHtml = options.length
      ? '<ul class="option-list">' + options.map(function (option) {
          return '<li class="option-item' + (option.recommended ? ' recommended' : '') + '">' +
            '<p class="entry-title">' + esc(option.id || '') + ' ' +
              (option.recommended ? '<span class="badge badge-resolved">recommended</span>' : '') + '</p>' +
            '<p>' + esc(option.text || '') + '</p>' +
            (option.consequence ? '<span class="option-consequence">Consequence: ' + esc(option.consequence) + '</span>' : '') +
            '</li>';
        }).join('') + '</ul>'
      : '<p class="empty-state">No options.</p>';

    var thread = Array.isArray(item.thread) ? item.thread : [];
    var threadHtml = thread.length
      ? '<ol class="thread-list">' + thread.map(function (entry) {
          return '<li class="thread-entry">' +
            '<p class="comment-meta"><strong>' + esc(entry.by) + '</strong> &middot; ' + esc(entry.at || '') + '</p>' +
            '<p class="pre-wrap">' + esc(entry.text || '') + '</p>' +
            '</li>';
        }).join('') + '</ol>'
      : '<p class="empty-state">No thread entries.</p>';

    var resolutionHtml = '';
    if (item.resolution) {
      resolutionHtml = '<section class="card"><h2>Resolution</h2><dl class="kv">' +
        '<dt>Action</dt><dd>' + esc(item.resolution.action || '') + '</dd>' +
        '<dt>Reference</dt><dd>' + (item.resolution.ref ? documentLink(item.resolution.ref) : '<span class="muted">None</span>') + '</dd>' +
        '</dl></section>';
    }

    var decisionText = item.decision != null && item.decision !== ''
      ? '<span class="pre-wrap">' + esc(item.decision) + '</span>'
      : '<span class="muted">No decision recorded.</span>';

    var closedBanner = closed
      ? '<div class="banner banner-warning">This item has status "' + esc(item.status) +
        '". Reply, resolve and wontfix actions are disabled.</div>'
      : '';

    var actionOptions = [
      { value: '', label: 'Select an action' },
      { value: 'rule_updated', label: 'rule_updated' },
      { value: 'adr_updated', label: 'adr_updated' },
      { value: 'new_rule', label: 'new_rule' },
      { value: 'none', label: 'none' }
    ].map(function (option) {
      return '<option value="' + esc(option.value) + '">' + esc(option.label) + '</option>';
    }).join('');

    var html = backLinkHtml('#/inbox', 'Inbox') +
      pageHeaderHtml(item.title || item.id,
        esc(item.id) + ' &middot; ' + kindBadge(item.kind) + ' ' + inboxStatusBadge(item.status) + ' ' +
          blockingBadge(item.blocking) +
          (item.severity ? ' ' + kindBadge('severity: ' + item.severity) : ''),
        refreshButtonHtml()) +
      '<div class="stack">' +
        closedBanner +
        '<section class="card"><h2>Metadata</h2><dl class="kv">' +
          '<dt>Identifier</dt><dd class="mono">' + esc(item.id) + '</dd>' +
          '<dt>Kind</dt><dd>' + esc(item.kind || '') + '</dd>' +
          '<dt>Status</dt><dd>' + inboxStatusBadge(item.status) + '</dd>' +
          '<dt>Blocking</dt><dd>' + (item.blocking ? 'Yes' : 'No') + '</dd>' +
          '<dt>Opened by</dt><dd>' + esc(item.opened_by || '') + '</dd>' +
          '<dt>Assigned to</dt><dd>' + esc(item.assigned_to || '') + '</dd>' +
          '<dt>Severity</dt><dd>' + esc(item.severity || '\u2014') + '</dd>' +
          '<dt>Decision</dt><dd>' + decisionText + '</dd>' +
        '</dl></section>' +
        '<section class="card"><h2>Targets</h2>' + targetsHtml + '</section>' +
        '<section class="card"><h2>Evidence</h2>' + evidenceHtml + '</section>' +
        '<section class="card"><h2>Options</h2>' + optionsListHtml + '</section>' +
        '<section class="card"><h2>Thread</h2>' + threadHtml + '</section>' +
        resolutionHtml +
        '<section class="card"><h2>Actions</h2>' +
          '<div class="stack">' +
            '<form class="form" id="inbox-reply-form" novalidate>' +
              '<h3>Reply</h3>' +
              '<p class="field-hint">A reply moves an open item to answered.</p>' +
              '<div class="field"><label for="inbox-reply-text">Reply text</label>' +
                '<textarea id="inbox-reply-text" rows="3" required' + disabledAttr + '></textarea></div>' +
              '<div class="form-feedback" id="inbox-reply-feedback"></div>' +
              '<div class="form-actions"><button type="submit" class="button button-primary"' + disabledAttr + '>Send reply</button></div>' +
            '</form>' +
            '<form class="form" id="inbox-resolve-form" novalidate>' +
              '<h3>Resolve</h3>' +
              '<div class="form-grid">' +
                '<div class="field"><label for="inbox-resolve-action">Resolution action</label>' +
                  '<select id="inbox-resolve-action" required' + disabledAttr + '>' + actionOptions + '</select></div>' +
                '<div class="field"><label for="inbox-resolve-ref">Reference</label>' +
                  '<input type="text" id="inbox-resolve-ref" placeholder="Document identifier" required' + disabledAttr + '>' +
                  '<span class="field-hint">Required when the action is not "none".</span></div>' +
              '</div>' +
              '<div class="form-grid">' +
                '<div class="field"><label for="inbox-resolve-text">Note (optional)</label>' +
                  '<textarea id="inbox-resolve-text" rows="2"' + disabledAttr + '></textarea></div>' +
                '<div class="field"><label for="inbox-resolve-decision">Decision (optional)</label>' +
                  '<textarea id="inbox-resolve-decision" rows="2"' + disabledAttr + '></textarea></div>' +
              '</div>' +
              '<div class="form-feedback" id="inbox-resolve-feedback"></div>' +
              '<div class="form-actions"><button type="submit" class="button button-primary"' + disabledAttr + '>Resolve item</button></div>' +
            '</form>' +
            '<form class="form" id="inbox-wontfix-form" novalidate>' +
              '<h3>Wontfix</h3>' +
              '<div class="field"><label for="inbox-wontfix-text">Wontfix reason</label>' +
                '<textarea id="inbox-wontfix-text" rows="3" required' + disabledAttr + '></textarea></div>' +
              '<div class="form-feedback" id="inbox-wontfix-feedback"></div>' +
              '<div class="form-actions"><button type="submit" class="button button-danger"' + disabledAttr + '>Mark wontfix</button></div>' +
            '</form>' +
          '</div>' +
        '</section>' +
        commentsCardHtml(item.id, commentsResult.ok ? commentsResult.items : null, commentsResult.ok ? null : commentsResult.error) +
      '</div>';

    app.innerHTML = html;
    bindRefreshButtons();
    setupCommentsPanel(item.id, commentsResult.ok ? null : commentsResult.error);
    bindInboxActions(item, closed);
  }

  function bindInboxActions(item, closed) {
    var replyForm = document.getElementById('inbox-reply-form');
    if (replyForm) {
      replyForm.addEventListener('submit', async function (event) {
        event.preventDefault();
        if (closed) return;
        var textarea = document.getElementById('inbox-reply-text');
        var feedback = document.getElementById('inbox-reply-feedback');
        var text = textarea ? textarea.value.trim() : '';
        if (!text) {
          showErrorIn(feedback, { message: 'Reply text is required.' });
          if (textarea) textarea.focus();
          return;
        }
        var button = replyForm.querySelector('button[type="submit"]');
        clearFeedback(feedback);
        if (button) button.disabled = true;
        try {
          await api('/api/inbox/' + encodeURIComponent(item.id) + '/reply', {
            method: 'POST',
            body: { text: text }
          });
          showToast('Reply stored. The inbox item is answered.', 'success');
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
        if (!action) {
          showErrorIn(feedback, { message: 'An action is required.' });
          if (actionSelect) actionSelect.focus();
          return;
        }
        if (action !== 'none' && !ref) {
          showErrorIn(feedback, { message: 'A reference is required when the action is not none.' });
          if (refInput) refInput.focus();
          return;
        }
        var body = { action: action };
        if (ref) body.ref = ref;
        var note = textArea ? textArea.value.trim() : '';
        if (note) body.text = note;
        var decision = decisionArea ? decisionArea.value.trim() : '';
        if (decision) body.decision = decision;
        var button = resolveForm.querySelector('button[type="submit"]');
        if (button) button.disabled = true;
        try {
          await api('/api/inbox/' + encodeURIComponent(item.id) + '/resolve', {
            method: 'POST',
            body: body
          });
          showToast('Inbox item resolved.', 'success');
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
        if (!reason) {
          showErrorIn(feedback, { message: 'A reason is required to mark an item wontfix.' });
          if (textarea) textarea.focus();
          return;
        }
        var button = wontfixForm.querySelector('button[type="submit"]');
        clearFeedback(feedback);
        if (button) button.disabled = true;
        try {
          await api('/api/inbox/' + encodeURIComponent(item.id) + '/wontfix', {
            method: 'POST',
            body: { text: reason }
          });
          showToast('Inbox item marked wontfix.', 'success');
          await reloadView({ preserveScroll: true });
        } catch (error) {
          showErrorIn(feedback, error, 'Could not mark item wontfix.');
          if (button) button.disabled = false;
        }
      });
    }
  }

  // ---------------------------------------------------------------------------
  // Decisions views
  // ---------------------------------------------------------------------------

  async function renderDecisionsList(seq) {
    var decisions = await api('/api/decisions');
    if (!isCurrent(seq)) return;
    var list = Array.isArray(decisions) ? decisions : [];

    var content;
    if (!list.length) {
      content = '<p class="empty-state">No decision records in the repository.</p>';
    } else {
      var rows = list.map(function (dec) {
        var href = '#/decisions/' + encodeURIComponent(dec.id);
        return '<tr>' +
          '<td class="id-cell"><a href="' + esc(href) + '">' + esc(dec.id) + '</a> ' + blockingBadge(dec.blocking) + '</td>' +
          '<td>' + esc(String(dec.kind || '').toUpperCase()) + '</td>' +
          '<td><a href="' + esc(href) + '">' + esc(dec.title || '') + '</a></td>' +
          '<td>' + decisionStatusBadge(dec) + '</td>' +
          '<td class="nowrap">' + esc(dec.rev != null ? dec.rev : '') + '</td>' +
          '<td>' + freshBadge(dec.fresh) + '</td>' +
          '</tr>';
      }).join('');
      content = '<div class="table-wrap"><table class="data-table">' +
        '<caption>' + esc(list.length) + ' decision records</caption>' +
        '<thead><tr><th scope="col">Identifier</th><th scope="col">Kind</th><th scope="col">Title</th>' +
        '<th scope="col">Status</th><th scope="col">Rev</th><th scope="col">Freshness</th></tr></thead>' +
        '<tbody>' + rows + '</tbody></table></div>';
    }

    app.innerHTML = pageHeaderHtml('Decisions', 'Architecture and technical decision records.', refreshButtonHtml()) +
      '<div class="stack">' +
        '<section class="card">' +
          '<h2>Create a decision record</h2>' +
          '<form class="form" id="decision-create-form" novalidate>' +
            '<div class="form-grid">' +
              '<div class="field"><label for="decision-kind">Kind</label>' +
                '<select id="decision-kind" name="kind">' +
                  optionsHtml(['adr', 'tdr'], { adr: 'ADR (architecture)', tdr: 'TDR (technical)' }, 'adr') +
                '</select></div>' +
              '<div class="field"><label for="decision-title">Title</label>' +
                '<input type="text" id="decision-title" name="title" required maxlength="200"></div>' +
            '</div>' +
            '<div class="form-feedback" id="decision-create-feedback"></div>' +
            '<div class="form-actions"><button type="submit" class="button button-primary">Create decision record</button></div>' +
          '</form>' +
        '</section>' +
        '<section class="card"><h2>Decision records</h2>' + content + '</section>' +
      '</div>';

    bindRefreshButtons();

    var createForm = document.getElementById('decision-create-form');
    if (createForm) {
      createForm.addEventListener('submit', async function (event) {
        event.preventDefault();
        var kindSelect = document.getElementById('decision-kind');
        var titleInput = document.getElementById('decision-title');
        var feedback = document.getElementById('decision-create-feedback');
        var title = titleInput ? titleInput.value.trim() : '';
        clearFeedback(feedback);
        if (!title) {
          showErrorIn(feedback, { message: 'A title is required for a new decision record.' });
          if (titleInput) titleInput.focus();
          return;
        }
        var button = createForm.querySelector('button[type="submit"]');
        if (button) button.disabled = true;
        try {
          var created = await api('/api/decisions', {
            method: 'POST',
            body: { kind: kindSelect ? kindSelect.value : 'adr', title: title }
          });
          showToast('Decision ' + created.id + ' created.', 'success');
          window.location.hash = '#/decisions/' + encodeURIComponent(created.id);
        } catch (error) {
          showErrorIn(feedback, error, 'Could not create decision record.');
          if (button) button.disabled = false;
        }
      });
    }
  }

  function alternativesHtml(alternatives) {
    var list = Array.isArray(alternatives) ? alternatives : [];
    if (!list.length) return '<p class="empty-state">No alternatives.</p>';
    return '<ul class="entry-list">' + list.map(function (alt) {
      return '<li class="entry"><p class="entry-title">' + esc(alt.option || '') + '</p>' +
        '<p class="pre-wrap">' + esc(alt.reason || '') + '</p></li>';
    }).join('') + '</ul>';
  }

  async function renderDecisionDetail(route, seq) {
    var id = route.parts[1];
    var dec = await api('/api/decisions/' + encodeURIComponent(id));
    if (!isCurrent(seq)) return;
    var blocking = Array.isArray(dec.blocking) ? dec.blocking : [];
    var hasBlocking = blocking.length > 0;
    var kindText = String(dec.kind || '').toUpperCase();

    var subtitle = esc(dec.id) + ' &middot; ' + esc(kindText) + ' &middot; rev ' + esc(dec.rev) + ' ' +
      decisionStatusBadge(dec) + ' ' + freshBadge(dec.fresh) + ' ' + blockingBadge(hasBlocking);

    var html = backLinkHtml('#/decisions', 'Decisions') +
      pageHeaderHtml(dec.title || dec.id, subtitle, refreshButtonHtml()) +
      '<div class="stack">' +
        blockingRefsCardHtml(blocking) +
        '<section class="card"><h2>Metadata</h2><dl class="kv">' +
          '<dt>Identifier</dt><dd class="mono">' + esc(dec.id) + '</dd>' +
          '<dt>Kind</dt><dd>' + esc(kindText) + '</dd>' +
          '<dt>Status</dt><dd>' + decisionStatusBadge(dec) + '</dd>' +
          '<dt>Date</dt><dd>' + esc(dec.date || '\u2014') + '</dd>' +
          '<dt>Revision</dt><dd>' + esc(dec.rev != null ? dec.rev : '') + '</dd>' +
          '<dt>Semantic hash</dt><dd class="mono break">' + esc(dec.semantic_hash || '') + '</dd>' +
          '<dt>Validated hash</dt><dd class="mono break">' + esc(dec.validated_hash || 'Not validated') + '</dd>' +
          '<dt>Freshness</dt><dd>' + freshBadge(dec.fresh) + '</dd>' +
          (dec.supersedes ? '<dt>Supersedes</dt><dd>' + documentLink(dec.supersedes) + '</dd>' : '') +
        '</dl></section>' +
        '<section class="card"><h2>Context</h2><p class="pre-wrap">' + esc(dec.context || '') + '</p></section>' +
        '<section class="card"><h2>Decision</h2><p class="pre-wrap">' + esc(dec.decision || '') + '</p></section>' +
        '<section class="card"><h2>Consequences</h2><p class="pre-wrap">' + esc(dec.consequences || '') + '</p></section>' +
        '<section class="card"><h2>Alternatives</h2>' + alternativesHtml(dec.alternatives) + '</section>' +
        '<section class="card"><h2>Links</h2>' + linksListHtml(dec.links) + '</section>' +
        '<section class="card">' +
          '<h2>Review actions</h2>' +
          '<p class="muted small">Accept and reject actions need human confirmation and the terminal review token. A rejection needs a non-empty reason.</p>' +
          '<div class="form-actions">' +
            '<button type="button" class="button button-primary" id="decision-accept-button">Accept decision</button>' +
            '<button type="button" class="button button-danger" id="decision-reject-button">Reject decision</button>' +
          '</div>' +
          '<div id="review-feedback" class="form-feedback"></div>' +
        '</section>' +
        commentsCardHtml(dec.id, dec.comments, null) +
      '</div>';

    app.innerHTML = html;
    bindRefreshButtons();
    setupCommentsPanel(dec.id, null);
    bindDecisionReviewActions(dec);
  }

  function bindDecisionReviewActions(dec) {
    var acceptButton = document.getElementById('decision-accept-button');
    var rejectButton = document.getElementById('decision-reject-button');
    var feedback = document.getElementById('review-feedback');
    if (!acceptButton || !rejectButton) return;

    acceptButton.addEventListener('click', async function () {
      var confirmed = await askConfirm({
        title: 'Accept decision ' + dec.id,
        message: 'Record human acceptance for ' + dec.id +
          '? The current semantic hash becomes the validated hash.',
        confirmText: 'Accept decision'
      });
      if (!confirmed) return;
      clearFeedback(feedback);
      acceptButton.disabled = true;
      rejectButton.disabled = true;
      try {
        var outcome = await performReview(function (token) {
          return api('/api/decisions/' + encodeURIComponent(dec.id) + '/accept', {
            method: 'POST',
            body: {},
            token: token
          });
        });
        if (outcome.cancelled) {
          acceptButton.disabled = false;
          rejectButton.disabled = false;
          return;
        }
        showToast('Decision ' + dec.id + ' accepted.', 'success');
        await reloadView({ preserveScroll: true });
      } catch (error) {
        showErrorIn(feedback, error, 'Acceptance failed.');
        acceptButton.disabled = false;
        rejectButton.disabled = false;
      }
    });

    rejectButton.addEventListener('click', async function () {
      var reason = await askReason({
        title: 'Reject decision ' + dec.id,
        message: 'A rejection adds the reason as an open comment on the decision record.',
        confirmText: 'Reject decision',
        label: 'Rejection reason',
        danger: true
      });
      if (!reason) return;
      clearFeedback(feedback);
      acceptButton.disabled = true;
      rejectButton.disabled = true;
      try {
        var outcome = await performReview(function (token) {
          return api('/api/decisions/' + encodeURIComponent(dec.id) + '/reject', {
            method: 'POST',
            body: { reason: reason },
            token: token
          });
        });
        if (outcome.cancelled) {
          acceptButton.disabled = false;
          rejectButton.disabled = false;
          return;
        }
        showToast('Decision ' + dec.id + ' rejected.', 'success');
        await reloadView({ preserveScroll: true });
      } catch (error) {
        showErrorIn(feedback, error, 'Rejection failed.');
        acceptButton.disabled = false;
        rejectButton.disabled = false;
      }
    });
  }

  // ---------------------------------------------------------------------------
  // Files view
  // ---------------------------------------------------------------------------

  function directoryOf(path) {
    var idx = path.lastIndexOf('/');
    return idx === -1 ? '.' : path.slice(0, idx);
  }

  function baseName(path) {
    var idx = path.lastIndexOf('/');
    return idx === -1 ? path : path.slice(idx + 1);
  }

  function renderFileLinesHtml(content) {
    var lines = String(content == null ? '' : content).split('\n');
    return '<pre class="file-content" tabindex="0" aria-label="File content">' + lines.map(function (line, index) {
      var number = index + 1;
      return '<span class="file-line" id="L' + String(number) + '">' + esc(line) + '</span>';
    }).join('') + '</pre>';
  }

  function selectEditorLine(editor, content, lineNumber) {
    var lines = String(content == null ? '' : content).split('\n');
    if (lineNumber < 1 || lineNumber > lines.length) return;
    var before = 0;
    var i;
    for (i = 0; i < lineNumber - 1; i += 1) {
      before += lines[i].length + 1;
    }
    var lineText = lines[lineNumber - 1] || '';
    var style = window.getComputedStyle(editor);
    var lineHeight = parseFloat(style.lineHeight);
    if (!isFinite(lineHeight) || lineHeight <= 0) lineHeight = (parseFloat(style.fontSize) || 14) * 1.5;
    var paddingTop = parseFloat(style.paddingTop) || 0;
    editor.scrollTop = Math.max(0, paddingTop + (lineNumber - 1) * lineHeight - editor.clientHeight / 2);
    try {
      editor.focus();
      editor.setSelectionRange(before, before + lineText.length);
    } catch (error) {
      // Line selection is a convenience only.
    }
  }

  function showFileConflict(container, filePath, onReloaded) {
    container.textContent = '';
    container.className = 'banner banner-error';
    container.setAttribute('role', 'alert');
    var p = document.createElement('p');
    p.textContent = 'Conflict: the file changed on the server since you loaded it. ' +
      'Your edits are still in the editor. Reload the file to get the current content.';
    container.appendChild(p);
    var button = document.createElement('button');
    button.type = 'button';
    button.className = 'button button-small';
    button.textContent = 'Reload file';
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

  function bindFileEditor(filePath, initialEtag) {
    var form = document.getElementById('file-edit-form');
    var editor = document.getElementById('file-editor');
    var feedback = document.getElementById('file-save-feedback');
    var conflictBox = document.getElementById('file-conflict');
    var etagEl = document.getElementById('file-etag');
    if (!form || !editor) return;
    var currentEtag = initialEtag || '';

    form.addEventListener('submit', async function (event) {
      event.preventDefault();
      clearFeedback(feedback);
      if (conflictBox) {
        conflictBox.textContent = '';
        conflictBox.className = '';
      }
      var button = form.querySelector('button[type="submit"]');
      if (button) button.disabled = true;
      try {
        var saved = await api('/api/files', {
          method: 'PUT',
          body: { path: filePath, content: editor.value, etag: currentEtag }
        });
        currentEtag = saved && saved.etag ? saved.etag : currentEtag;
        if (etagEl) etagEl.textContent = currentEtag;
        if (saved && typeof saved.content === 'string' && saved.content !== editor.value) {
          editor.value = saved.content;
        }
        showSuccessIn(feedback, 'File saved.');
        showToast('File saved: ' + filePath, 'success');
      } catch (error) {
        if (error instanceof ApiError && error.status === 409) {
          if (conflictBox) {
            showFileConflict(conflictBox, filePath, function (reloaded) {
              currentEtag = reloaded.etag || '';
              editor.value = typeof reloaded.content === 'string' ? reloaded.content : '';
              if (etagEl) etagEl.textContent = currentEtag;
              clearFeedback(feedback);
              if (conflictBox) {
                conflictBox.textContent = '';
                conflictBox.className = '';
              }
              showSuccessIn(feedback, 'File reloaded from the server. Earlier edits were discarded.');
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

    var contentPromise = api('/api/files/content?path=' + encodeURIComponent(filePath)).then(function (data) {
      return { ok: true, data: data };
    }).catch(function (error) {
      return { ok: false, error: error };
    });
    var commentsPromise = api(withQuery('/api/comments', { target: target })).then(function (comments) {
      return { ok: true, items: comments };
    }).catch(function (error) {
      return { ok: false, error: error };
    });
    var results = await Promise.all([contentPromise, commentsPromise]);
    if (!isCurrent(seq) || !pane.isConnected) return;
    var contentResult = results[0];
    var commentsResult = results[1];

    if (!contentResult.ok) {
      pane.innerHTML = '<div class="stack">' +
        '<section class="card error-page"><h2>File error</h2><div id="file-load-error"></div></section>' +
        commentsCardHtml(target, commentsResult.ok ? commentsResult.items : null, commentsResult.ok ? null : commentsResult.error) +
        '</div>';
      var loadError = document.getElementById('file-load-error');
      if (loadError) showErrorIn(loadError, contentResult.error, 'Could not open file ' + filePath + '.');
      setupCommentsPanel(target, commentsResult.ok ? null : commentsResult.error);
      return;
    }

    var file = contentResult.data || {};
    var resolvedPath = file.path || filePath;
    var content = typeof file.content === 'string' ? file.content : '';
    var editable = !!file.editable;
    var kind = file.kind || '';
    var etag = file.etag || '';

    var metaHtml = '<div class="editor-toolbar">' +
      '<div><h2 class="break" style="font-size:1rem;margin:0">' + esc(resolvedPath) + '</h2>' +
      '<p class="comment-meta">' +
        (kind ? kindBadge(kind) + ' ' : '') +
        (editable ? '<span class="badge badge-ok">editable</span>' : '<span class="badge badge-neutral">read-only</span>') +
        ' <span class="mono">ETag: <span id="file-etag">' + esc(etag) + '</span></span></p></div>' +
      '</div>';

    var bodyHtml;
    if (editable) {
      bodyHtml = '<form class="form" id="file-edit-form" novalidate>' +
        metaHtml +
        '<div class="field"><label for="file-editor">Content</label>' +
          '<textarea id="file-editor" class="editor" spellcheck="false">' + esc(content) + '</textarea></div>' +
        '<div class="form-feedback" id="file-save-feedback"></div>' +
        '<div id="file-conflict"></div>' +
        '<div class="form-actions"><button type="submit" class="button button-primary">Save file</button></div>' +
        '</form>';
    } else {
      bodyHtml = metaHtml +
        '<div class="field"><span class="field-label">Content</span>' +
          renderFileLinesHtml(content) + '</div>';
    }

    pane.innerHTML = '<div class="stack">' +
      '<section class="card">' + bodyHtml + '</section>' +
      commentsCardHtml(target, commentsResult.ok ? commentsResult.items : null, commentsResult.ok ? null : commentsResult.error) +
      '</div>';

    setupCommentsPanel(target, commentsResult.ok ? null : commentsResult.error);

    if (editable) {
      bindFileEditor(resolvedPath, etag);
      if (lineNumber > 0) {
        var editor = document.getElementById('file-editor');
        if (editor) selectEditorLine(editor, content, lineNumber);
      }
    } else if (lineNumber > 0) {
      var lineEl = document.getElementById('L' + String(lineNumber));
      if (lineEl) {
        lineEl.classList.add('highlight');
        try {
          lineEl.scrollIntoView({ block: 'center' });
        } catch (error) {
          lineEl.scrollIntoView();
        }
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

    var groups = {};
    files.forEach(function (file) {
      if (!file || !file.path) return;
      var dir = directoryOf(file.path);
      if (!groups[dir]) groups[dir] = [];
      groups[dir].push(file);
    });
    var dirs = Object.keys(groups).sort();

    var treeHtml;
    if (!files.length) {
      treeHtml = '<p class="empty-state">No files available.</p>';
    } else {
      treeHtml = dirs.map(function (dir) {
        var items = groups[dir].slice().sort(function (a, b) {
          if (a.path < b.path) return -1;
          if (a.path > b.path) return 1;
          return 0;
        });
        var itemHtml = items.map(function (file) {
          var active = file.path === selectedPath;
          var href = '#/files?path=' + encodeURIComponent(file.path);
          return '<li><a class="file-link' + (active ? ' active' : '') + '" href="' + esc(href) + '"' +
            (active ? ' aria-current="page"' : '') + ' title="' + esc(file.path) + '">' +
            '<span class="break">' + esc(baseName(file.path)) + '</span>' +
            (file.kind ? '<span class="file-kind">' + esc(file.kind) + '</span>' : '') +
            '</a></li>';
        }).join('');
        return '<section class="file-group">' +
          '<h3 class="file-group-title">' + esc(dir) + '</h3>' +
          '<ul class="file-list">' + itemHtml + '</ul>' +
          '</section>';
      }).join('');
    }

    var paneHtml = selectedPath
      ? '<p class="loading" role="status">Loading file...</p>'
      : '<div class="card"><p class="empty-state">Select a file from the list to view its content.</p></div>';

    app.innerHTML = pageHeaderHtml('Files', 'Specification files and repository source files.', refreshButtonHtml()) +
      '<div class="files-layout">' +
        '<aside class="card file-tree" aria-label="Files">' +
          '<h2 style="font-size:1rem">Files</h2>' + treeHtml +
        '</aside>' +
        '<div class="file-pane" id="file-pane">' + paneHtml + '</div>' +
      '</div>';
    bindRefreshButtons();

    if (selectedPath) {
      await loadFilePane(selectedPath, lineNumber, seq);
    }
  }

  // ---------------------------------------------------------------------------
  // Verification view
  // ---------------------------------------------------------------------------

  function issueHtml(issue) {
    var location = issue.file
      ? fileLocationLink(issue.file, issue.line)
      : '<span class="muted">No file location</span>';
    var details = [];
    if (issue.document) details.push('Document: ' + documentLink(issue.document));
    if (issue.unit) details.push('Unit: <span class="mono">' + esc(issue.unit) + '</span>');
    if (issue.tag_kind) details.push('Tag candidate kind: ' + esc(issue.tag_kind));
    if (issue.target) details.push('Target: ' + documentLink(issue.target));
    var hashHtml = '';
    if (issue.old_hash || issue.current_hash) {
      hashHtml = '<p class="hash-pair">' + esc(issue.old_hash || '\u2014') + ' &rarr; ' +
        esc(issue.current_hash || '\u2014') + '</p>';
    }
    return '<li class="issue-item">' +
      '<div class="issue-head">' + verifyStatusBadge(issue.kind) +
        (details.length ? '<span class="comment-meta">' + details.join(' &middot; ') + '</span>' : '') +
      '</div>' +
      '<p>' + esc(issue.message || '') + '</p>' +
      '<p class="comment-meta">Location: ' + location + '</p>' +
      hashHtml +
      '</li>';
  }

  function verificationDocumentCardHtml(doc) {
    var route = documentRoute(doc.id);
    var title = route
      ? '<a href="' + esc(route) + '">' + esc(doc.id) + '</a>'
      : esc(doc.id);
    return '<section class="card">' +
      '<div class="doc-card-header"><h2>' + title + '</h2>' +
        '<span>' + verifyStatusBadge(doc.status) +
        (doc.ok ? '' : ' <span class="badge badge-stale">gaps</span>') + '</span></div>' +
      '<dl class="kv">' +
        '<dt>Kind</dt><dd>' + esc(doc.kind || '') + '</dd>' +
        '<dt>Status</dt><dd>' + esc(doc.status || '') + '</dd>' +
        '<dt>Revision</dt><dd>' + esc(doc.rev != null ? doc.rev : '\u2014') + '</dd>' +
        '<dt>Hash</dt><dd class="mono break">' + esc(doc.hash || '') + '</dd>' +
      '</dl>' +
      '<h3 class="section-title">Rows</h3>' +
      verificationRowsTableHtml(doc.rows, 'Verification rows for ' + doc.id) +
      '</section>';
  }

  async function renderVerify(seq) {
    var report = await api('/api/verify');
    if (!isCurrent(seq)) return;
    var documents = Array.isArray(report.documents) ? report.documents : [];
    var issues = Array.isArray(report.issues) ? report.issues : [];
    updateGapCountFromReport(report);

    var issuesHtml = issues.length
      ? '<ul class="issue-list">' + issues.map(issueHtml).join('') + '</ul>'
      : '<p class="empty-state">No verification issues.</p>';

    var documentsHtml = documents.length
      ? documents.map(verificationDocumentCardHtml).join('')
      : '<p class="empty-state">No documents in the verification report.</p>';

    var html = pageHeaderHtml('Verification', 'Coverage, freshness and orphan report from the current repository state.', refreshButtonHtml()) +
      '<div class="stack">' +
        '<section class="card"><h2>Summary</h2><dl class="kv">' +
          '<dt>Overall</dt><dd>' + (report.ok
            ? '<span class="badge badge-ok">ok</span>'
            : '<span class="badge badge-stale">gaps found</span>') + '</dd>' +
          '<dt>Documents</dt><dd>' + esc(documents.length) + '</dd>' +
          '<dt>Stale</dt><dd>' + esc(report.stale_count != null ? report.stale_count : 0) + '</dd>' +
          '<dt>Missing</dt><dd>' + esc(report.missing_count != null ? report.missing_count : 0) + '</dd>' +
          '<dt>Unknown</dt><dd>' + esc(report.unknown_count != null ? report.unknown_count : 0) + '</dd>' +
          '<dt>Malformed</dt><dd>' + esc(report.malformed_count != null ? report.malformed_count : 0) + '</dd>' +
          '<dt>Orphans</dt><dd>' + esc(report.orphan_count != null ? report.orphan_count : 0) + '</dd>' +
          '<dt>Deprecated</dt><dd>' + esc(report.deprecated_count != null ? report.deprecated_count : 0) + '</dd>' +
        '</dl></section>' +
        '<section class="card"><h2>Issues</h2>' + issuesHtml + '</section>' +
        documentsHtml +
      '</div>';

    app.innerHTML = html;
    bindRefreshButtons();
  }

  // ---------------------------------------------------------------------------
  // Comments list view
  // ---------------------------------------------------------------------------

  function commentsListHtml(comments) {
    var list = Array.isArray(comments) ? comments : [];
    if (!list.length) return '<p class="empty-state">No comments match the filters.</p>';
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
    var initialTarget = route.query.get('target') || '';
    var initialStatus = route.query.get('status') || '';
    if (['', 'open', 'resolved'].indexOf(initialStatus) === -1) initialStatus = '';
    var initialParams = { target: initialTarget, status: initialStatus };
    var comments = await api(withQuery('/api/comments', initialParams));
    if (!isCurrent(seq)) return;

    var statusLabels = { '': 'All statuses', open: 'Open', resolved: 'Resolved' };
    var html = pageHeaderHtml('Comments', 'All comments on documents and files.', refreshButtonHtml()) +
      '<div class="stack">' +
        '<section class="card">' +
          '<form class="filter-bar" id="comments-filter-form">' +
            '<div class="field"><label for="comments-filter-target">Target</label>' +
              '<input type="text" id="comments-filter-target" value="' + esc(initialTarget) +
                '" placeholder="Document identifier or file:PATH"></div>' +
            '<div class="field"><label for="comments-filter-status">Status</label>' +
              '<select id="comments-filter-status">' +
                optionsHtml(['', 'open', 'resolved'], statusLabels, initialStatus) +
              '</select></div>' +
            '<div class="field"><button type="submit" class="button button-primary">Apply filters</button></div>' +
          '</form>' +
        '</section>' +
        '<section class="card"><h2>Comment list</h2><div id="comments-results">' +
          commentsListHtml(comments) + '</div></section>' +
      '</div>';

    app.innerHTML = html;
    bindRefreshButtons();

    var form = document.getElementById('comments-filter-form');
    var targetInput = document.getElementById('comments-filter-target');
    var statusSelect = document.getElementById('comments-filter-status');
    var resultsEl = document.getElementById('comments-results');

    async function refreshList() {
      var params = {
        target: targetInput ? targetInput.value.trim() : '',
        status: statusSelect ? statusSelect.value : ''
      };
      writeHashQuery('/comments', params);
      if (!resultsEl) return;
      resultsEl.innerHTML = '<p class="loading" role="status">Loading...</p>';
      try {
        var fresh = await api(withQuery('/api/comments', params));
        if (!resultsEl.isConnected) return;
        resultsEl.innerHTML = commentsListHtml(fresh);
      } catch (error) {
        if (!resultsEl.isConnected) return;
        resultsEl.innerHTML = '<div id="comments-list-error"></div>';
        var errorEl = document.getElementById('comments-list-error');
        if (errorEl) showErrorIn(errorEl, error, 'Could not load comments.');
      }
    }

    if (form) {
      form.addEventListener('submit', function (event) {
        event.preventDefault();
        refreshList();
      });
    }
    if (statusSelect) statusSelect.addEventListener('change', refreshList);
  }

  // ---------------------------------------------------------------------------
  // Initialization
  // ---------------------------------------------------------------------------

  async function init() {
    state.token = readStoredToken();
    updateTokenButton();

    var tokenButton = document.getElementById('token-button');
    if (tokenButton) {
      tokenButton.addEventListener('click', async function () {
        var token = await askToken('Enter the terminal review token printed by tropis serve. The token stays in this session only.');
        if (token) showToast('Review token stored for this tab session.', 'success');
      });
    }

    initTermTooltips();
    window.addEventListener('hashchange', function () {
      renderRoute({ preserveScroll: false });
    });

    var skipLink = document.getElementById('skip-link');
    if (skipLink) {
      skipLink.addEventListener('click', function (event) {
        event.preventDefault();
        var main = document.getElementById('main-content');
        if (main) main.focus();
      });
    }

    await refreshNavGapCount();
    await renderRoute({ preserveScroll: false });
  }

  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', init);
  } else {
    init();
  }
})();
