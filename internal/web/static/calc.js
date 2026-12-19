/* Cálculo de juros de mora (Diretiva 2011/7/UE) — espelha internal/latepay em Go.
 * Dinheiro em centavos inteiros; BigInt para aritmética exata; arredondamento meio para cima. */
(function (root, factory) {
  if (typeof module === 'object' && module.exports) module.exports = factory();
  else root.DevidoCalc = factory();
})(typeof self !== 'undefined' ? self : this, function () {
  'use strict';
  var MARGIN_BP = 800;          // 8 pontos percentuais
  var FIXED_CENTS = 4000;       // 40 EUR
  var MAX_CENTS = 100000000000; // igual a latepay.MaxPrincipalCents

  // "1234,56" | "1234.56" | "1 234,5" -> centavos (Number) ou null
  function parseMoney(s) {
    s = String(s == null ? '' : s).replace(/[\s\u00a0]/g, '').replace(',', '.');
    if (!/^\d{1,12}(\.\d{1,2})?$/.test(s)) return null;
    var parts = s.split('.');
    var frac = (parts[1] || '') + '00';
    var cents = Number(parts[0]) * 100 + Number(frac.slice(0, 2));
    return cents > 0 && cents <= MAX_CENTS ? cents : null;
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

  // juros simples, meio para cima: (2*P*bp*d + den) / (2*den), den = 10000*365
  function interestCents(principalCents, annualBP, days) {
    if (!(principalCents > 0) || principalCents > MAX_CENTS || days <= 0 || annualBP <= 0) return 0;
    var den = 10000n * 365n;
    var num = BigInt(principalCents) * BigInt(annualBP) * BigInt(days);
    return Number((2n * num + den) / (2n * den));
  }

  function stageFor(days) {
    if (days <= 0) return 'not_due';
    if (days < 7) return 'friendly';
    if (days < 21) return 'firm';
    return 'formal';
  }

  // referenceBP: taxa do BCE em pontos-base (2,65% = 265)
  function calculate(principalCents, dueISO, asOfISO, referenceBP) {
    var days = daysOverdue(dueISO, asOfISO);
    if (days === null || !(principalCents > 0)) return null;
    var interest = interestCents(principalCents, referenceBP + MARGIN_BP, days);
    var comp = days > 0 ? FIXED_CENTS : 0;
    return { days: days, interest: interest, compensation: comp, total: principalCents + interest + comp,
             annualBP: referenceBP + MARGIN_BP, stage: stageFor(days) };
  }

  function formatMoney(cents) {
    var whole = String(Math.floor(cents / 100)).replace(/\B(?=(\d{3})+(?!\d))/g, '.');
    return whole + ',' + String(cents % 100).padStart(2, '0') + ' EUR';
  }
  function formatBP(bp) { return Math.floor(bp / 100) + ',' + String(bp % 100).padStart(2, '0') + '%'; }

  // "2,65" | "2.65" -> pontos-base (265) ou null
  function parseRateBP(s) {
    s = String(s == null ? '' : s).trim().replace(',', '.');
    if (!/^\d{1,2}(\.\d{1,2})?$/.test(s)) return null;
    var v = Math.round(parseFloat(s) * 100);
    return v >= 0 && v <= 5000 ? v : null;
  }

  return { parseMoney: parseMoney, daysOverdue: daysOverdue, interestCents: interestCents, stageFor: stageFor,
           calculate: calculate, formatMoney: formatMoney, formatBP: formatBP, parseRateBP: parseRateBP,
           MARGIN_BP: MARGIN_BP, FIXED_CENTS: FIXED_CENTS };
});
