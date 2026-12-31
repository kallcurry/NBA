(() => {
  if (window !== top) return;
  const send = (command) => {
    if (window.webkit?.messageHandlers?.courtside)
      window.webkit.messageHandlers.courtside.postMessage(command);
    else window.chrome?.webview?.postMessage(command);
  };
  const mount = () => {
    const host = document.createElement("div");
    host.style.cssText =
      "position:fixed;top:12px;right:12px;z-index:2147483647;transition:opacity .18s";
    const root = host.attachShadow({ mode: "closed" });
    root.innerHTML = `<style>
      div{display:flex;align-items:center;background:#081426cd;border-radius:18px;color:white;padding:2px;backdrop-filter:blur(14px)}
      button{display:grid;place-items:center;color:inherit;border:none;background:transparent;width:34px;height:30px;border-radius:16px;cursor:pointer}
      button:hover,button:focus-visible{background:#54739488}button:last-child:hover{background:#cc3451}
      button:first-child{cursor:move;color:#b9d5ef}
      </style><div></div>`;
    for (const [cmd, label, path] of [
      ["move", "拖动窗口", "M6 4h1m3 0h1M6 8h1m3 0h1M6 12h1m3 0h1"],
      ["sound", "打开声音", "M2 6h3l4-3v10l-4-3H2zM11 6l4 4m0-4-4 4"],
      ["min", "最小化", "M2 8h12"],
      ["max", "最大化或还原", "M3 3h10v10H3z"],
      ["close", "关闭", "M3 3l10 10M3 13L13 3"],
    ]) {
      const button = document.createElement("button");
      button.title = label;
      button.setAttribute("aria-label", label);
      button.innerHTML =
        '<svg width="15" height="15" viewBox="0 0 16 16"><path d="' +
        path +
        '" fill="none" stroke="currentColor" stroke-linejoin="round" stroke-width="1.5"/></svg>';
      if (cmd === "move")
        button.onmousedown = (e) => {
          if (!e.button) send(cmd);
        };
      else if (cmd === "sound") {
        const update = () => {
          const v = document.querySelector("video");
          const muted = !v || v.muted || v.volume === 0;
          button.title = muted ? "打开声音 (M)" : "静音 (M)";
          button.setAttribute("aria-label", button.title);
          button
            .querySelector("path")
            .setAttribute(
              "d",
              muted ? path : "M2 6h3l4-3v10l-4-3H2zM11 5q3 3 0 6M13 3q4 5 0 10",
            );
        };
        document.addEventListener("volumechange", update, true);
        button.onclick = () => {
          const v = document.querySelector("video");
          if (v) {
            if (v.volume === 0) {
              v.volume = 0.7;
              v.muted = false;
            } else v.muted = !v.muted;
            update();
          }
        };
      } else button.onclick = () => send(cmd);
      root.querySelector("div").appendChild(button);
    }
    document.documentElement.appendChild(host);
    let timer;
    const reveal = () => {
      host.style.opacity = "1";
      host.style.pointerEvents = "auto";
      clearTimeout(timer);
      timer = setTimeout(() => {
        if (host.matches(":hover") || host.matches(":focus-visible")) return;
        host.style.opacity = "0";
        host.style.pointerEvents = "none";
      }, 1900);
    };
    addEventListener("mousemove", reveal, true);
    host.onfocusin = reveal;
    host.onmouseleave = reveal;
    document.addEventListener("mouseleave", () => {
      host.style.opacity = "0";
      host.style.pointerEvents = "none";
    });
    reveal();
  };
  addEventListener("DOMContentLoaded", mount, { once: true });
})();
