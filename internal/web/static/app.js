// Pequenos comportamentos sem inline-script (compatível com a CSP).
document.addEventListener('submit', function (e) {
  var msg = e.target.getAttribute && e.target.getAttribute('data-confirm');
  if (msg && !window.confirm(msg)) e.preventDefault();
});
var copy = document.getElementById('copy');
if (copy) {
  copy.addEventListener('click', function () {
    var t = document.getElementById('letter');
    t.select();
    if (navigator.clipboard) navigator.clipboard.writeText(t.value);
    else document.execCommand('copy');
    copy.textContent = 'Copiado ✓';
  });
}
