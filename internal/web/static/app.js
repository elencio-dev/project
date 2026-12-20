// Comportamentos pequenos, sem inline-script (compatível com a CSP).
document.addEventListener('submit', function (e) {
  var msg = e.target.getAttribute && e.target.getAttribute('data-confirm');
  if (msg && !window.confirm(msg)) e.preventDefault();
});

// Mensagem: copiar texto
var copy = document.getElementById('copy');
if (copy) {
  copy.addEventListener('click', function () {
    var t = document.getElementById('letter');
    t.select();
    var label = copy.querySelector('span');
    var done = function () { label.textContent = 'Copiado!'; setTimeout(function () { label.textContent = 'Copiar texto'; }, 2000); };
    if (navigator.clipboard) navigator.clipboard.writeText(t.value).then(done, function () { document.execCommand('copy'); done(); });
    else { document.execCommand('copy'); done(); }
  });
}

// Nova fatura: atalhos de prazo (emissão + N dias)
document.querySelectorAll('.chip-btn[data-days]').forEach(function (b) {
  b.addEventListener('click', function () {
    var issue = document.getElementById('issue'), due = document.getElementById('due');
    if (!issue || !due || !issue.value) return;
    var p = issue.value.split('-');
    var d = new Date(Date.UTC(+p[0], +p[1] - 1, +p[2] + Number(b.dataset.days)));
    due.value = d.toISOString().slice(0, 10);
  });
});

// Esconde mensagens de sucesso ao fim de alguns segundos
var toast = document.querySelector('.toast');
if (toast) setTimeout(function () { toast.style.display = 'none'; }, 7000);
