// Corre com: node --test internal/web/static/calc.test.js
// Os vetores são os mesmos de internal/latepay/latepay_test.go: garantem paridade Go <-> JS.
const test = require('node:test');
const assert = require('node:assert/strict');
const C = require('./calc.js');

test('interesse: valores conhecidos (2,65% + 8% = 10,65%)', () => {
  const bp = 265 + 800;
  assert.equal(C.interestCents(100000, bp, 30), 875);
  assert.equal(C.interestCents(100000, bp, 365), 10650);
  assert.equal(C.interestCents(100000, bp, 0), 0);
  assert.equal(C.interestCents(100000, bp, -5), 0);
  assert.equal(C.interestCents(1, bp, 1), 0);
  assert.equal(C.interestCents(100000000000, bp, 365), 10650000000);
});

test('arredondamento meio para cima', () => {
  assert.equal(C.interestCents(365, 100, 50), 1); // exatamente 0,5
  assert.equal(C.interestCents(365, 100, 49), 0);
});

test('dias de atraso', () => {
  assert.equal(C.daysOverdue('2026-03-10', '2026-03-01'), 0);
  assert.equal(C.daysOverdue('2026-03-10', '2026-03-10'), 0);
  assert.equal(C.daysOverdue('2026-03-10', '2026-03-11'), 1);
  assert.equal(C.daysOverdue('2026-03-10', '2026-04-09'), 30);
  assert.equal(C.daysOverdue('2026-01-31', '2026-03-01'), 29);
  assert.equal(C.daysOverdue('2026-02-31', '2026-03-01'), null); // data inexistente
  assert.equal(C.daysOverdue('lixo', '2026-03-01'), null);
});

test('calculate: caso do painel (1000 EUR, 29 dias)', () => {
  const r = C.calculate(100000, '2026-01-31', '2026-03-01', 265);
  assert.deepEqual([r.days, r.interest, r.compensation, r.total, r.stage], [29, 846, 4000, 104846, 'formal']);
});

test('calculate: não vencida não gera encargos', () => {
  const r = C.calculate(50000, '2026-06-30', '2026-06-01', 265);
  assert.deepEqual([r.interest, r.compensation, r.total, r.stage], [0, 0, 50000, 'not_due']);
});

test('estágios', () => {
  const m = { '-3': 'not_due', 0: 'not_due', 1: 'friendly', 6: 'friendly', 7: 'firm', 20: 'firm', 21: 'formal', 400: 'formal' };
  for (const [d, s] of Object.entries(m)) assert.equal(C.stageFor(Number(d)), s);
});

test('parseMoney igual ao Go (ParseMoney)', () => {
  const ok = { '1234,56': 123456, '1234.56': 123456, '1 234,5': 123450, '10': 1000, '0,01': 1 };
  for (const [i, w] of Object.entries(ok)) assert.equal(C.parseMoney(i), w, i);
  for (const i of ['', '-5', 'abc', '1,234,56', '1,234', '0', '0,00', '99999999999999', '1e3', '+5'])
    assert.equal(C.parseMoney(i), null, i);
});

test('formatação', () => {
  assert.equal(C.formatMoney(0), '0,00 EUR');
  assert.equal(C.formatMoney(5), '0,05 EUR');
  assert.equal(C.formatMoney(123456), '1.234,56 EUR');
  assert.equal(C.formatMoney(100000000), '1.000.000,00 EUR');
  assert.equal(C.formatBP(1065), '10,65%');
});

test('parseRateBP', () => {
  assert.equal(C.parseRateBP('2,65'), 265);
  assert.equal(C.parseRateBP('2.65'), 265);
  assert.equal(C.parseRateBP('0'), 0);
  assert.equal(C.parseRateBP('x'), null);
  assert.equal(C.parseRateBP('-1'), null);
  assert.equal(C.parseRateBP('51'), null);
});
