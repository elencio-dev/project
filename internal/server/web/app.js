// Faxina — interface. Sem dependências; todo texto vindo do disco entra por textContent, nunca como HTML.
(function () {
  'use strict';
  var CSRF = document.querySelector('meta[name=csrf]').content;
  var $ = function (id) { return document.getElementById(id); };
  var SVG = 'http://www.w3.org/2000/svg';

  var state = { items: [], notes: [], selected: new Set(), filter: 'all', total: 0, busy: false };
  var KINDS = { all: 'Todos', cache: 'Caches', project: 'Projetos', docker: 'Docker', leftover: 'Sobras' };

  function el(tag, cls, text) {
    var n = document.createElement(tag);
    if (cls) n.className = cls;
    if (text != null) n.textContent = text;
    return n;
  }
  function icon(name, cls) {
    var s = document.createElementNS(SVG, 'svg');
    s.setAttribute('class', 'i' + (cls ? ' ' + cls : ''));
    s.setAttribute('aria-hidden', 'true');
    var u = document.createElementNS(SVG, 'use');
    u.setAttribute('href', '/static/icons.svg#' + name);
    s.appendChild(u);
    return s;
  }
  function fmt(b) {
    var u = ['B', 'KiB', 'MiB', 'GiB', 'TiB'], i = 0, v = b;
    while (v >= 1024 && i < u.length - 1) { v /= 1024; i++; }
    return (i === 0 ? String(v) : v.toFixed(1).replace('.', ',')) + ' ' + u[i];
  }
  function api(method, path, body) {
    var opt = { method: method, headers: {}, credentials: 'same-origin' };
    if (method !== 'GET') { opt.headers['X-CSRF'] = CSRF; opt.headers['Content-Type'] = 'application/json'; }
    if (body) opt.body = JSON.stringify(body);
    return fetch(path, opt).catch(function () {
      var e = new Error('O Faxina foi encerrado ou não responde. Abra-o de novo no terminal.');
      e.offline = true;
      throw e;
    }).then(function (r) {
      if (!r.ok) return r.text().then(function (t) { throw new Error(t.trim() || ('Erro ' + r.status)); });
      return r.json();
    });
  }

  // Lista do que será removido de fato (nomes de containers e imagens), recolhida.
  function contents(it) {
    var d = el('details', 'contents');
    d.appendChild(el('summary', null, 'Ver ' + it.contents.length + (it.contents.length === 1 ? ' nome' : ' nomes')));
    var ul = el('ul');
    it.contents.forEach(function (n) { ul.appendChild(el('li', null, n)); });
    d.appendChild(ul);
    d.addEventListener('click', function (e) { e.stopPropagation(); });
    return d;
  }

  // ---------- discos ----------
  function renderDisks(disks) {
    var box = $('disks');
    box.textContent = '';
    (disks || []).forEach(function (d) {
      var pct = d.total ? Math.round(d.used / d.total * 100) : 0;
      var card = el('article', 'disk' + (pct >= 92 ? ' crit' : pct >= 85 ? ' high' : ''));
      var head = el('header');
      var h = el('h3'); h.appendChild(icon('hard-drive')); h.appendChild(document.createTextNode(d.label));
      var side = el('span');
      if (pct >= 90) side.appendChild(el('span', 'tag', 'Quase cheio '));
      side.appendChild(el('span', 'pct', pct + '% usado'));
      head.appendChild(h); head.appendChild(side);
      var g = el('div', 'gauge'); g.setAttribute('role', 'progressbar');
      g.setAttribute('aria-valuenow', String(pct)); g.setAttribute('aria-valuemin', '0'); g.setAttribute('aria-valuemax', '100');
      g.setAttribute('aria-label', 'Uso de ' + d.label);
      var bar = el('i'); bar.style.width = pct + '%'; g.appendChild(bar);
      var free = el('p', 'free');
      var b = el('b', null, fmt(d.free));
      free.appendChild(b); free.appendChild(document.createTextNode(' livres de ' + fmt(d.total)));
      card.appendChild(head); card.appendChild(g); card.appendChild(free);
      box.appendChild(card);
    });
  }
  function loadDisks() { return api('GET', '/api/system').then(function (s) { renderDisks(s.disks); }).catch(function () {}); }

  // ---------- escaneamento ----------
  function setStatus(text, spin) {
    var s = $('status'); s.textContent = '';
    if (spin) s.appendChild(icon('loader-circle', 'spin'));
    s.appendChild(document.createTextNode(text || ''));
  }
  function setBusy(b) {
    state.busy = b;
    ['scan', 'scan2', 'clean'].forEach(function (id) { var n = $(id); if (n) n.disabled = b; });
  }
  function startScan() {
    setBusy(true);
    $('empty').hidden = true; $('done').hidden = true; $('results').hidden = true; $('bar').hidden = true;
    state.selected.clear();
    setStatus('Iniciando…', true);
    api('POST', '/api/scan', { days: parseInt($('days').value, 10) }).then(poll).catch(fail);
  }
  function poll() {
    api('GET', '/api/scan').then(function (st) {
      if (st.state === 'running') {
        setStatus(st.stage + (st.found ? ' · ' + st.found + ' itens' : ''), true);
        setTimeout(poll, 400);
      } else if (st.state === 'done') {
        finishScan(st);
      } else if (st.state === 'error') {
        fail(new Error(st.error || 'O escaneamento falhou.'));
      } else {
        setBusy(false);
      }
    }).catch(fail);
  }
  function fail(e) {
    setBusy(false);
    if (e.offline) { // a lista já não vale: não há servidor, e algo pode ter sido apagado
      state.items = []; state.selected.clear();
      $('results').hidden = true; $('bar').hidden = true; $('empty').hidden = true;
      setStatus(e.message, false);
      window.scrollTo(0, 0);
      return;
    }
    setStatus('Erro: ' + e.message, false); $('empty').hidden = state.items.length > 0;
  }
  function finishScan(st) {
    setBusy(false);
    state.items = st.result.items || []; state.notes = st.result.notes || []; state.total = st.result.total || 0;
    state.filter = 'all';
    setStatus('Escaneamento concluído.', false);
    if (state.items.length === 0) {
      $('results').hidden = true; $('empty').hidden = false;
      setStatus('Nada para liberar com os critérios atuais. Seu ambiente está limpo.', false);
      return;
    }
    $('results').hidden = false;
    render();
  }

  // ---------- lista ----------
  function visible() { return state.items.filter(function (it) { return state.filter === 'all' || it.kind === state.filter; }); }
  function selectedItems() { return state.items.filter(function (it) { return state.selected.has(it.id); }); }

  function render() {
    $('k-total').textContent = fmt(state.total);
    renderTabs(); renderRows(); renderNotes(); renderSelection();
  }
  function renderTabs() {
    var tabs = $('tabs'); tabs.textContent = '';
    Object.keys(KINDS).forEach(function (k) {
      var list = state.items.filter(function (it) { return k === 'all' || it.kind === k; });
      if (k !== 'all' && list.length === 0) return;
      var b = el('button', 'tab'); b.type = 'button'; b.setAttribute('role', 'tab');
      b.setAttribute('aria-selected', String(state.filter === k));
      b.appendChild(document.createTextNode(KINDS[k] + ' '));
      b.appendChild(el('span', 'n', String(list.length)));
      b.addEventListener('click', function () { state.filter = k; render(); });
      tabs.appendChild(b);
    });
  }
  function renderRows() {
    var rows = $('rows'); rows.textContent = '';
    var list = visible();
    var max = list.reduce(function (m, it) { return Math.max(m, it.bytes); }, 1);
    list.forEach(function (it) {
      var tr = el('tr', state.selected.has(it.id) ? 'sel' : '');
      var c0 = el('td', 'chk');
      var cb = document.createElement('input'); cb.type = 'checkbox'; cb.checked = state.selected.has(it.id);
      cb.setAttribute('aria-label', 'Selecionar ' + it.name + (it.group ? ' de ' + it.group : ''));
      c0.appendChild(cb);
      var c1 = el('td');
      var nm = el('div', 'name');
      nm.appendChild(document.createTextNode(it.name + (it.group ? ' · ' + it.group : '')));
      nm.appendChild(el('span', 'kind', KINDS[it.kind] || it.kind));
      c1.appendChild(nm);
      if (it.path) c1.appendChild(el('div', 'path', it.path));
      c1.appendChild(el('div', 'hint', it.detail));
      c1.appendChild(el('div', 'hint', 'Para recuperar: ' + it.hint));
      if (it.contents) c1.appendChild(contents(it));
      var c2 = el('td');
      var bd = el('span', 'badge ' + (it.risk === 'seguro' ? 'safe' : 'caution'));
      bd.appendChild(icon(it.risk === 'seguro' ? 'shield-check' : 'triangle-alert'));
      bd.appendChild(document.createTextNode(it.risk === 'seguro' ? 'Seguro' : 'Atenção'));
      c2.appendChild(bd);
      var c3 = el('td', 'r');
      c3.appendChild(el('div', 'size', fmt(it.bytes)));
      var mini = el('div', 'bar-mini'); var fill = el('i'); fill.style.width = Math.max(2, Math.round(it.bytes / max * 100)) + '%';
      mini.appendChild(fill); c3.appendChild(mini);
      tr.appendChild(c0); tr.appendChild(c1); tr.appendChild(c2); tr.appendChild(c3);
      function toggle() {
        if (state.selected.has(it.id)) state.selected.delete(it.id); else state.selected.add(it.id);
        tr.className = state.selected.has(it.id) ? 'sel' : ''; cb.checked = state.selected.has(it.id);
        renderSelection();
      }
      cb.addEventListener('click', function (e) { e.stopPropagation(); toggle(); });
      tr.addEventListener('click', toggle);
      rows.appendChild(tr);
    });
    var all = $('all'); var vis = visible();
    all.checked = vis.length > 0 && vis.every(function (it) { return state.selected.has(it.id); });
  }
  function renderNotes() {
    var n = $('notes'); n.textContent = '';
    state.notes.forEach(function (t) { var c = el('div', 'callout'); c.appendChild(icon('info')); c.appendChild(document.createTextNode(' ' + t)); n.appendChild(c); });
  }
  function renderSelection() {
    var sel = selectedItems();
    var bytes = sel.reduce(function (s, it) { return s + it.bytes; }, 0);
    $('k-sel').textContent = fmt(bytes);
    $('k-count').textContent = sel.length + (sel.length === 1 ? ' item' : ' itens');
    $('bar').hidden = sel.length === 0;
    $('bar-size').textContent = fmt(bytes);
    $('bar-count').textContent = '· ' + sel.length + (sel.length === 1 ? ' item selecionado' : ' itens selecionados');
  }

  $('all').addEventListener('change', function (e) {
    visible().forEach(function (it) { if (e.target.checked) state.selected.add(it.id); else state.selected.delete(it.id); });
    renderRows(); renderSelection();
  });
  $('pick-safe').addEventListener('click', function () {
    state.items.forEach(function (it) { if (it.risk === 'seguro') state.selected.add(it.id); });
    renderRows(); renderSelection();
  });
  $('pick-none').addEventListener('click', function () { state.selected.clear(); renderRows(); renderSelection(); });

  // ---------- confirmação ----------
  var dlg = $('dlg');
  $('clean').addEventListener('click', function () {
    var sel = selectedItems(); if (!sel.length) return;
    var bytes = sel.reduce(function (s, it) { return s + it.bytes; }, 0);
    $('dlg-n').textContent = sel.length + (sel.length === 1 ? ' item (' : ' itens (') + fmt(bytes) + ')';
    var list = $('dlg-list'); list.textContent = '';
    sel.forEach(function (it) {
      var li = el('li'); var nm = el('span', null, it.name + (it.group ? ' · ' + it.group : ''));
      if (it.contents) nm.appendChild(contents(it));
      li.appendChild(nm);
      li.appendChild(el('span', 's', fmt(it.bytes))); list.appendChild(li);
    });
    var caution = sel.filter(function (it) { return it.risk !== 'seguro'; });
    var cb = $('dlg-caution'); cb.textContent = ''; cb.hidden = caution.length === 0;
    if (caution.length) {
      cb.appendChild(el('strong', null, caution.length + (caution.length === 1 ? ' item exige atenção: ' : ' itens exigem atenção: ')));
      cb.appendChild(document.createTextNode(caution.map(function (it) { return it.name; }).join(', ') + '. Pode levar tempo, voltar com outras versões ou perder algo que só existe aqui.'));
    }
    $('ack').checked = false; $('confirm').disabled = true;
    dlg.showModal();
  });
  $('ack').addEventListener('change', function (e) { $('confirm').disabled = !e.target.checked; });
  dlg.addEventListener('close', function () { if (dlg.returnValue === 'ok') doClean(); dlg.returnValue = ''; });

  function doClean() {
    var ids = Array.from(state.selected);
    setBusy(true); setStatus('Apagando…', true);
    api('POST', '/api/clean', { ids: ids }).then(pollClean).catch(fail);
  }
  function pollClean() {
    api('GET', '/api/clean').then(function (st) {
      if (st.state === 'running') {
        var n = (st.results || []).length;
        setStatus('Apagando ' + (n + 1 > st.total ? st.total : n + 1) + ' de ' + st.total + (st.current ? ' · ' + st.current : '') + '…', true);
        setTimeout(pollClean, 400);
        return;
      }
      setBusy(false); setStatus('', false);
      state.items = []; state.selected.clear();
      loadDisks();
      showDone(st);
    }).catch(fail);
  }
  function showDone(res) {
    $('results').hidden = true; $('bar').hidden = true; $('empty').hidden = true;
    var d = $('done'); d.textContent = ''; d.hidden = false;
    var h = el('div', 'done-hero');
    var touched = (res.results || []).some(function (r) { return !r.error || r.partial; });
    h.appendChild(icon(touched ? 'circle-check' : 'info', 'xl'));
    h.appendChild(el('div', 'big', fmt(res.freed)));
    h.appendChild(el('p', 'muted', touched ? 'a mais de espaço livre, medido no disco. Estimativa dos itens: ' + fmt(res.estimated) + '.' : 'Nada foi apagado.'));
    if (res.stopped) h.appendChild(el('p', 'muted', 'A limpeza foi interrompida; os itens restantes não foram tocados.'));
    if (res.closing) h.appendChild(el('p', 'muted', 'O Faxina foi encerrado. Para escanear de novo, abra-o no terminal.'));
    d.appendChild(h);
    var ul = el('ul', 'res-list');
    (res.results || []).forEach(function (r) {
      var li = el('li'); var l = el('span', null, (r.name || r.id) + (r.group ? ' · ' + r.group : ''));
      if (r.group && r.path) l.appendChild(el('div', 'path', r.path));
      if (r.error) l.appendChild(el('div', 'err', r.error));
      li.appendChild(l); li.appendChild(el('span', 'size', r.partial ? 'em parte' : r.error ? 'não apagado' : '~' + fmt(r.bytes))); ul.appendChild(li);
    });
    d.appendChild(ul);
    var tip = el('div', 'callout'); tip.appendChild(icon('info'));
    tip.appendChild(document.createTextNode(' No WSL, o espaço volta ao Windows quando o disco virtual (VHDX) encolhe. Se o C: não mudar, feche o WSL (wsl --shutdown) e consulte a documentação do WSL sobre compactar o VHDX.'));
    d.appendChild(tip);
    d.setAttribute('tabindex', '-1'); d.focus();
    if (res.closing) return;
    var again = el('button', 'btn primary'); again.type = 'button';
    again.appendChild(icon('refresh-cw')); again.appendChild(document.createTextNode('Escanear de novo'));
    again.addEventListener('click', startScan);
    var row = el('div', 'dlg-actions'); row.appendChild(again); d.appendChild(row);
  }

  $('scan').addEventListener('click', startScan);
  $('scan2').addEventListener('click', startScan);

  // ---------- início ----------
  loadDisks();
  function resumeScan() { return api('GET', '/api/scan').then(function (st) {
    if (st.state === 'running') { setBusy(true); $('empty').hidden = true; poll(); }
    else if (st.state === 'done' && st.result) { $('empty').hidden = true; finishScan(st); }
  }); }
  api('GET', '/api/clean').then(function (st) {
    if (st.state !== 'running') return resumeScan();
    setBusy(true); $('empty').hidden = true; pollClean();
  }).catch(function () {});
})();
