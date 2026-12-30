// Mini mode on YouTube and YouTube Music: the picture fills the window, with the browser's own controls on hover.
// Nothing is read back to the app. `window.__streamMini()` puts the page back.
(() => {
  if (window.__streamMini) return;
  const style = document.createElement("style");
  style.textContent = "video[data-stream-mini]{position:fixed!important;inset:0!important;width:100vw!important;height:100vh!important;" +
    "max-width:none!important;max-height:none!important;margin:0!important;padding:0!important;border:0!important;" +
    "transform:none!important;object-fit:contain!important;background:#000!important}html{overflow:hidden!important}";
  let held = null;
  // The page's own click handler would undo what the browser's controls just did.
  const own = (e) => e.stopPropagation();
  const drop = () => {
    if (!held) return;
    held.removeEventListener("click", own);
    if (held.matches(":popover-open")) held.hidePopover();
    held.removeAttribute("popover");
    held.removeAttribute("data-stream-mini");
    held.controls = false;
    held = null;
  };
  const fill = () => {
    const area = (v) => v.clientWidth * v.clientHeight;
    const best = [...document.querySelectorAll("video")].filter((v) => v.videoWidth).sort((a, b) => area(b) - area(a))[0];
    if (!best || (best === held && held.matches(":popover-open"))) return;
    drop();
    if (!style.isConnected) document.head.append(style);
    held = best;
    held.setAttribute("data-stream-mini", "");
    held.popover = "manual";
    held.showPopover();
    held.controls = true;
    held.controlsList?.add("nofullscreen", "noremoteplayback");
    held.addEventListener("click", own);
  };
  const timer = setInterval(fill, 500);
  window.__streamMini = () => {
    clearInterval(timer);
    drop();
    style.remove();
    delete window.__streamMini;
  };
  fill();
})();
