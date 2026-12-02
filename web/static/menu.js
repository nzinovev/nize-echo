const menu = document.getElementById('menu');
const opener = document.getElementById('menu-open');
if (menu && typeof menu.showModal === 'function') {
  document.body.classList.add('nz-enhanced');
  opener.addEventListener('click', () => {
    menu.showModal();
    opener.setAttribute('aria-expanded', 'true');
    document.body.classList.add('nz-menu-open');
  });
  menu.addEventListener('close', () => {
    document.body.classList.remove('nz-menu-open');
    opener.setAttribute('aria-expanded', 'false');
    opener.focus();
  });
  matchMedia('(min-width: 720px)').addEventListener('change', event => {
    if (event.matches && menu.open) menu.close();
  });
}
