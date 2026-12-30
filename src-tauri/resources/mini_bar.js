// Mini mode has no title bar. One small button over the page goes back to the full window, and dragging the page moves
// the window. The page cannot call the app, so both speak through the page's title. Nothing changes the page's layout.
// `window.__streamMiniBar()` takes it all away.
(() => {
  if (window.__streamMiniBar) return;
  const say = (word) => {
    const before = document.title;
    const said = "stream-mini:" + word;
    document.title = said;
    setTimeout(() => {
      if (document.title === said) document.title = before;
    }, 300);
  };
  const button = document.createElement("button");
  button.type = "button";
  button.id = "stream-mini-restore";
  button.popover = "manual";
  button.title = "Back to the full window";
  button.setAttribute("aria-label", button.title);
  button.style.cssText = "position:fixed;inset:8px 8px auto auto;width:32px;height:32px;margin:0;padding:8px;border:0;" +
    "border-radius:8px;background:rgba(0,0,0,.65);color:#fff;cursor:pointer;box-sizing:border-box;overflow:hidden";
  const ns = "http://www.w3.org/2000/svg";
  const icon = document.createElementNS(ns, "svg");
  icon.setAttribute("viewBox", "0 0 16 16");
  icon.style.cssText = "display:block;width:16px;height:16px;fill:none;stroke:currentColor;stroke-width:1.8";
  const square = document.createElementNS(ns, "path");
  square.setAttribute("d", "M2 2h12v12H2z");
  icon.append(square);
  button.append(icon);

  let idle;
  let from = null;
  const hide = () => {
    if (button.matches(":popover-open")) button.hidePopover();
  };
  // Shown afresh each time, so it lies over a video that was lifted to the top after it.
  const show = () => {
    if (!button.isConnected) document.documentElement.append(button);
    if (!button.matches(":popover-open")) button.showPopover();
    clearTimeout(idle);
    idle = setTimeout(() => {
      if (!button.matches(":hover")) hide();
    }, 2000);
  };
  const down = (e) => {
    // The bottom strip is where the players keep their controls and sliders.
    const free = e.button === 0 && !button.contains(e.target) && e.clientY < innerHeight - 80;
    from = free ? { x: e.clientX, y: e.clientY } : null;
  };
  const move = (e) => {
    show();
    if (from && e.buttons & 1 && Math.hypot(e.clientX - from.x, e.clientY - from.y) > 6) {
      from = null;
      say("drag");
    }
  };
  const up = () => {
    from = null;
  };
  button.addEventListener("click", (e) => {
    e.preventDefault();
    e.stopPropagation();
    say("leave");
  });
  addEventListener("mousedown", down, true);
  addEventListener("mousemove", move, true);
  addEventListener("mouseup", up, true);
  document.documentElement.addEventListener("mouseleave", hide);
  window.__streamMiniBar = () => {
    clearTimeout(idle);
    removeEventListener("mousedown", down, true);
    removeEventListener("mousemove", move, true);
    removeEventListener("mouseup", up, true);
    document.documentElement.removeEventListener("mouseleave", hide);
    button.remove();
    delete window.__streamMiniBar;
  };
})();
