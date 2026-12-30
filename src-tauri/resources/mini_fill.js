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
  // Seeking on the browser's bar can leave the song paused on YouTube Music: the bar pauses to scrub and does not go on.
  // A seek that follows such a pause at once goes on playing. A seek in an already paused song does not.
  let pausedAt = -Infinity;
  let resume = false;
  const paused = () => {
    pausedAt = performance.now();
  };
  const seeking = () => {
    resume ||= performance.now() - pausedAt < 300;
  };
  const seeked = () => {
    setTimeout(() => {
      if (resume && held?.paused) held.play();
      resume = false;
    }, 300);
  };
  const watched = [["pause", paused], ["seeking", seeking], ["seeked", seeked]];
  const drop = () => {
    if (!held) return;
    held.removeEventListener("click", own);
    for (const [name, heard] of watched) held.removeEventListener(name, heard);
    if (held.matches(":popover-open")) held.hidePopover();
    held.removeAttribute("popover");
    held.removeAttribute("data-stream-mini");
    held.controls = false;
    held = null;
  };
  const fill = () => {
    const area = (v) => v.clientWidth * v.clientHeight;
    const best = [...document.querySelectorAll("video")].filter((v) => v.videoWidth).sort((a, b) => area(b) - area(a))[0];
    // The site turns the controls off again with every new video it plays in the same element: no controls, no seek bar.
    if (held && !held.controls) held.controls = true;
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
    for (const [name, heard] of watched) held.addEventListener(name, heard);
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
