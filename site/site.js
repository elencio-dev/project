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
    var multa = C.parsePercentBP($('c-multa').value);
    var juros = C.parsePercentBP($('c-juros').value);
    if (cents === null) return reset('Informe um valor válido, por exemplo 1.234,56.');
    if (multa === null || juros === null) return reset('Informe multa e juros como porcentagem de 0 a 100, por exemplo 2 e 1.');
    var r = C.calculate(cents, $('c-due').value, $('c-asof').value, multa, juros);
    if (!r) return reset('Confira as datas.');
    show('');
    $('o-total').textContent = C.formatMoney(r.total);
    $('o-days').textContent = r.days + (r.days === 1 ? ' dia' : ' dias');
    $('o-multa').textContent = C.formatMoney(r.multa);
    $('o-juros').textContent = C.formatMoney(r.juros);
    var msg = {
      not_due: 'Ainda não venceu: sem multa nem juros. Um lembrete antecipado é uma boa ideia.',
      friendly: 'Sugestão: lembrete cordial.',
      firm: 'Sugestão: aviso firme com prazo de 7 dias.',
      formal: 'Sugestão: notificação formal com multa e juros.'
    };
    $('o-stage').textContent = msg[r.stage];
  }

  function reset(err) {
    show(err);
    ['o-total', 'o-days', 'o-multa', 'o-juros'].forEach(function (id) { $(id).textContent = '—'; });
    $('o-stage').textContent = '';
  }

  ['c-amount', 'c-due', 'c-asof', 'c-multa', 'c-juros'].forEach(function (id) { $(id).addEventListener('input', update); });
  $('calc-form').addEventListener('submit', function (e) { e.preventDefault(); update(); });
  update();
})();
