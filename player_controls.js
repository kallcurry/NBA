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
      else button.onclick = () => send(cmd);
      root.querySelector("div").appendChild(button);
    }
    if (location.hostname === "china.nba.cn") {
      document.addEventListener(
        "playing",
        (e) => {
          if (e.target instanceof HTMLVideoElement)
            e.target.scrollIntoView({ block: "center" });
        },
        true,
      );
      const back = document.createElement("button");
      back.title = "视频中心";
      back.textContent = "←";
      back.onclick = () => location.assign("/videos");
      root.querySelector("div").prepend(back);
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
