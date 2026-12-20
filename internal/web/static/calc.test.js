// Corre com: node --test internal/web/static/calc.test.js
// Os vetores são os mesmos de internal/latepay/latepay_test.go e web_test.go: garantem paridade Go <-> JS.
const test = require('node:test');
const assert = require('node:assert/strict');
const C = require('./calc.js');

test('juros: valores conhecidos (1% ao mês, pro rata die)', () => {
  assert.equal(C.jurosCents(100000, 100, 30), 1000);
  assert.equal(C.jurosCents(100000, 100, 29), 967);
  assert.equal(C.jurosCents(100000, 100, 1), 33);
  assert.equal(C.jurosCents(100000, 100, 0), 0);
  assert.equal(C.jurosCents(100000, 100, -5), 0);
  assert.equal(C.jurosCents(1, 100, 1), 0);
  assert.equal(C.jurosCents(100000000000, 100, 360), 12000000000);
});

test('arredondamento meio para cima', () => {
  assert.equal(C.jurosCents(1500, 100, 1), 1); // exatamente 0,5 centavo
  assert.equal(C.multaCents(50, 100, 1), 1);   // exatamente 0,5 centavo
  assert.equal(C.multaCents(3333, 1000, 3), 333);
});

test('multa', () => {
  assert.equal(C.multaCents(100000, 200, 1), 2000);
  assert.equal(C.multaCents(100000, 200, 0), 0);
  assert.equal(C.multaCents(100000, 0, 10), 0);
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

test('calculate: caso do painel (R$ 1.000, 29 dias, 2% + 1% ao mês)', () => {
  const r = C.calculate(100000, '2026-03-10', '2026-04-08', 200, 100);
  assert.deepEqual([r.days, r.multa, r.juros, r.total, r.stage], [29, 2000, 967, 102967, 'formal']);
});

test('calculate: não vencida não gera encargos', () => {
  const r = C.calculate(50000, '2026-06-30', '2026-06-01', 200, 100);
  assert.deepEqual([r.multa, r.juros, r.total, r.stage], [0, 0, 50000, 'not_due']);
});

test('estágios', () => {
  const m = { '-3': 'not_due', 0: 'not_due', 1: 'friendly', 6: 'friendly', 7: 'firm', 20: 'firm', 21: 'formal', 400: 'formal' };
  for (const [d, s] of Object.entries(m)) assert.equal(C.stageFor(Number(d)), s);
});

test('parseMoney igual ao Go (ParseMoney)', () => {
  const ok = { '1234,56': 123456, '1.234,56': 123456, '1234.56': 123456, '1 234,5': 123450, 'R$ 1.000,00': 100000, '10': 1000, '0,01': 1 };
  for (const [i, w] of Object.entries(ok)) assert.equal(C.parseMoney(i), w, i);
  for (const i of ['', '-5', 'abc', '1,234,56', '1,234', '1.234', '0', '0,00', '99999999999999', '1e3', '+5'])
    assert.equal(C.parseMoney(i), null, i);
});

test('formatação', () => {
  assert.equal(C.formatMoney(0), 'R$ 0,00');
  assert.equal(C.formatMoney(5), 'R$ 0,05');
  assert.equal(C.formatMoney(123456), 'R$ 1.234,56');
  assert.equal(C.formatMoney(100000000), 'R$ 1.000.000,00');
  assert.equal(C.formatBP(200), '2%');
  assert.equal(C.formatBP(150), '1,5%');
  assert.equal(C.formatBP(1065), '10,65%');
});

test('parsePercentBP', () => {
  const ok = { '2': 200, '2,5': 250, '1.25': 125, '0': 0, '10%': 1000, '100': 10000 };
  for (const [i, w] of Object.entries(ok)) assert.equal(C.parsePercentBP(i), w, i);
  for (const i of ['', 'x', '-1', '101', '1,234', '1,2,3']) assert.equal(C.parsePercentBP(i), null, i);
});
