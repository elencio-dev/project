/* Cálculo de multa e juros de mora (Brasil) — espelha internal/latepay em Go.
 * Dinheiro em centavos inteiros; BigInt para aritmética exata; arredondamento meio para cima. */
(function (root, factory) {
  if (typeof module === 'object' && module.exports) module.exports = factory();
  else root.DevidoCalc = factory();
})(typeof self !== 'undefined' ? self : this, function () {
  'use strict';
  var DEFAULT_MULTA_BP = 200;   // 2%
  var DEFAULT_JUROS_BP = 100;   // 1% ao mês
  var MAX_RATE_BP = 10000;      // 100%
  var MAX_CENTS = 100000000000; // igual a latepay.MaxPrincipalCents
  var DAYS_PER_MONTH = 30n;

  // "1234,56" | "1.234,56" | "1234.56" | "R$ 1 234,5" -> centavos (Number) ou null. Igual a web.ParseMoney.
  function parseMoney(s) {
    s = String(s == null ? '' : s).replace(/[\s\u00a0]/g, '').replace('R$', '');
    if (s.indexOf(',') !== -1) {
      if (s.split(',').length > 2) return null;
      s = s.replace(/\./g, '').replace(',', '.');
    }
    if (!/^\d{1,12}(\.\d{1,2})?$/.test(s)) return null;
    var parts = s.split('.');
    var frac = (parts[1] || '') + '00';
    var cents = Number(parts[0]) * 100 + Number(frac.slice(0, 2));
    return cents > 0 && cents <= MAX_CENTS ? cents : null;
  }

  // "2" | "2,5" | "1.25" | "10%" -> pontos-base (0..10000) ou null. Igual a web.ParsePercentBP.
  function parsePercentBP(s) {
    s = String(s == null ? '' : s).trim().replace(/%$/, '').trim().replace(',', '.');
    if (!/^\d{1,3}(\.\d{1,2})?$/.test(s)) return null;
    var v = Math.round(parseFloat(s) * 100);
    return v >= 0 && v <= MAX_RATE_BP ? v : null;
  }

  function utcDay(iso) {
    var m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(iso || '');
    if (!m) return null;
    var t = Date.UTC(+m[1], +m[2] - 1, +m[3]);
    var d = new Date(t);
    // rejeita datas inexistentes (ex.: 2026-02-31)
    return d.getUTCFullYear() === +m[1] && d.getUTCMonth() === +m[2] - 1 && d.getUTCDate() === +m[3] ? t : null;
  }

  // dias de atraso: contam a partir do dia seguinte ao vencimento
  function daysOverdue(dueISO, asOfISO) {
    var due = utcDay(dueISO), asOf = utcDay(asOfISO);
    if (due === null || asOf === null) return null;
    return Math.max(0, Math.round((asOf - due) / 86400000));
  }

  function roundDiv(num, den) { return Number((2n * num + den) / (2n * den)); }

  function validPrincipal(c) { return c > 0 && c <= MAX_CENTS; }

  // multa única: principal × multa, meio para cima
  function multaCents(principalCents, multaBP, days) {
    if (!validPrincipal(principalCents) || days <= 0 || multaBP <= 0) return 0;
    return roundDiv(BigInt(principalCents) * BigInt(multaBP), 10000n);
  }

  // juros simples pro rata die: principal × taxa mensal × dias / 30, meio para cima
  function jurosCents(principalCents, jurosMensaisBP, days) {
    if (!validPrincipal(principalCents) || days <= 0 || jurosMensaisBP <= 0) return 0;
    var num = BigInt(principalCents) * BigInt(jurosMensaisBP) * BigInt(days);
    return roundDiv(num, 10000n * DAYS_PER_MONTH);
  }

  function stageFor(days) {
    if (days <= 0) return 'not_due';
    if (days < 7) return 'friendly';
    if (days < 21) return 'firm';
    return 'formal';
  }

  function calculate(principalCents, dueISO, asOfISO, multaBP, jurosMensaisBP) {
    var days = daysOverdue(dueISO, asOfISO);
    if (days === null || !validPrincipal(principalCents)) return null;
    var multa = multaCents(principalCents, multaBP, days);
    var juros = jurosCents(principalCents, jurosMensaisBP, days);
    return { days: days, multa: multa, juros: juros, total: principalCents + multa + juros, stage: stageFor(days) };
  }

  function formatMoney(cents) {
    var whole = String(Math.floor(cents / 100)).replace(/\B(?=(\d{3})+(?!\d))/g, '.');
    return 'R$ ' + whole + ',' + String(cents % 100).padStart(2, '0');
  }

  // 200 -> "2%", 150 -> "1,5%", 1065 -> "10,65%". Igual a web.FormatPercentBP.
  function formatBP(bp) {
    var whole = Math.floor(bp / 100), frac = bp % 100;
    if (frac === 0) return whole + '%';
    if (frac % 10 === 0) return whole + ',' + (frac / 10) + '%';
    return whole + ',' + String(frac).padStart(2, '0') + '%';
  }

  return { parseMoney: parseMoney, parsePercentBP: parsePercentBP, daysOverdue: daysOverdue, multaCents: multaCents,
           jurosCents: jurosCents, stageFor: stageFor, calculate: calculate, formatMoney: formatMoney, formatBP: formatBP,
           DEFAULT_MULTA_BP: DEFAULT_MULTA_BP, DEFAULT_JUROS_BP: DEFAULT_JUROS_BP };
});
