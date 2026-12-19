// Calculadora e ligações para a aplicação (sem dependências).
(function () {
  'use strict';
  var C = window.DevidoCalc;
  var $ = function (id) { return document.getElementById(id); };

  // Se a aplicação já estiver no ar, os CTAs apontam para ela; senão ficam no GitHub.
  var app = (window.DEVIDO && window.DEVIDO.appUrl || '').replace(/\/+$/, '');
  if (/^https:\/\//.test(app)) {
    document.querySelectorAll('.js-cta').forEach(function (a) {
      a.href = app + (a.dataset.path || '/');
      a.textContent = a.dataset.appText || a.textContent;
    });
  }

  function iso(d) {
    var p = function (n) { return String(n).padStart(2, '0'); };
    return d.getFullYear() + '-' + p(d.getMonth() + 1) + '-' + p(d.getDate());
  }
  var today = new Date();
  var due = new Date(today.getFullYear(), today.getMonth(), today.getDate() - 30);
  $('c-asof').value = iso(today);
  $('c-due').value = iso(due);

  function show(err) {
    var box = $('c-error');
    box.hidden = !err;
    box.textContent = err || '';
  }

  function update() {
    var cents = C.parseMoney($('c-amount').value);
    var rate = C.parseRateBP($('c-rate').value);
    if (cents === null) return reset('Indique um valor válido, por exemplo 1234,56.');
    if (rate === null) return reset('Indique a taxa do BCE em %, por exemplo 2,65.');
    var r = C.calculate(cents, $('c-due').value, $('c-asof').value, rate);
    if (!r) return reset('Verifique as datas.');
    show('');
    $('o-total').textContent = C.formatMoney(r.total);
    $('o-days').textContent = r.days + (r.days === 1 ? ' dia' : ' dias');
    $('o-rate').textContent = C.formatBP(r.annualBP);
    $('o-interest').textContent = C.formatMoney(r.interest);
    $('o-comp').textContent = C.formatMoney(r.compensation);
    var msg = {
      not_due: 'Ainda não venceu: sem juros. Um lembrete antecipado é uma boa ideia.',
      friendly: 'Sugestão: lembrete cordial.',
      firm: 'Sugestão: aviso firme com prazo de 7 dias.',
      formal: 'Sugestão: interpelação formal com juros e indemnização.'
    };
    $('o-stage').textContent = msg[r.stage];
  }

  function reset(err) {
    show(err);
    ['o-total', 'o-days', 'o-rate', 'o-interest', 'o-comp'].forEach(function (id) { $(id).textContent = '—'; });
    $('o-stage').textContent = '';
  }

  ['c-amount', 'c-due', 'c-asof', 'c-rate'].forEach(function (id) { $(id).addEventListener('input', update); });
  $('calc-form').addEventListener('submit', function (e) { e.preventDefault(); update(); });
  update();
})();
