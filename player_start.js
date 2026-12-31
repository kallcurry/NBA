// Isolate the provider's own player. Never surface the surrounding document.
(() => {
  if (top !== window) return;
  const cn =
    location.hostname === "china.nba.cn" &&
    /^\/article\/\d{16}$/.test(location.pathname);
  const global =
    location.hostname === "www.nba.com" &&
    location.pathname.startsWith("/watch/embed/");
  const alternative = __ALTERNATIVE__;
  const expected = __DURATION__;
  let done = false,
    ticks = 0,
    tried = false,
    active = false;
  const mount = () => {
    const root = document.documentElement;
    if (!root) return false;
    root.style.backgroundColor = "#080d17";
    const style = document.createElement("style");
    style.textContent = `
      html, body { overflow:hidden!important;background:#080d17!important }
      
      html[data-court-playing] body * {visibility:hidden!important}
      html[data-court-playing] .court-surface,html[data-court-playing] .court-surface *{visibility:visible!important}
      .court-surface{position:fixed!important;inset:0!important;width:100vw!important;height:100vh!important;z-index:2147483600!important;background:#080d17!important}
      .court-surface video{object-fit:contain!important}
    `;
    root.appendChild(style);
    const cover = document.createElement("div");
    cover.style.cssText =
      "display:grid;place-content:center;justify-items:center;gap:18px;position:fixed;inset:0;z-index:2147483645;background:radial-gradient(ellipse at 50% 80%,#173752,#080d17 75%);color:#cbeaff;font:16px system-ui";
    const status = document.createElement("span");
    status.textContent = "正在准备视频…";
    cover.append(status);
    root.appendChild(cover);
    const fail = (ad = false) => {
      if (done) return;
      done = true;
      root.removeAttribute("data-court-playing");
      for (const v of document.querySelectorAll("video")) {
        v.muted = true;
        v.pause();
      }
      cover.style.display = "grid";
      if (!ad && cn && alternative) {
        location.replace(alternative);
        return;
      }
      status.textContent = ad ? "暂无无广告版本" : "这段视频暂时无法播放";
      const retry = document.createElement("button");
      retry.textContent = "重新加载";
      retry.style.cssText =
        "cursor:pointer;background:#cbeaff;color:#0d2034;border:0;border-radius:22px;padding:10px 26px;font:inherit";
      retry.onclick = () => location.reload();
      cover.append(retry);
    };
    document.addEventListener(
      "click",
      (e) => {
        if (e.target.closest?.("a[href]")) {
          e.preventDefault();
          e.stopImmediatePropagation();
        }
      },
      true,
    );
    window.open = () => null;
    let tapped = false;
    const nativePlay = () => {
      const button = [
        ...document.querySelectorAll("button,[role=button]"),
      ].find(
        (el) =>
          /^play( video)?$/i.test(
            el.getAttribute("aria-label") || el.title || "",
          ) && el.getBoundingClientRect().width,
      );
      if (!button) return false;
      button.focus({ preventScroll: true });
      button.click();
      return true;
    };
    document.addEventListener(
      "keydown",
      (e) => {
        const v = document.querySelector("video");
        if (
          !active ||
          !v ||
          e.target.closest?.("button,input") ||
          e.ctrlKey ||
          e.altKey ||
          e.metaKey
        )
          return;
        if (e.key === " ") {
          e.preventDefault();
          e.stopImmediatePropagation();
          if (v.paused) v.play();
          else v.pause();
        }
        if (e.key.toLowerCase() === "m") {
          e.preventDefault();
          e.stopImmediatePropagation();
          v.muted = !v.muted;
        }
      },
      true,
    );
    const timer = setInterval(() => {
      if (done) {
        clearInterval(timer);
        return;
      }
      const v = document.querySelector(
        cn ? ".article-live-wrap video" : "video",
      );
      const surface = cn
        ? v?.closest(".article-live-wrap")
        : v?.closest('.video-js,.jwplayer,[data-testid="video-player"]') ||
          v?.parentElement;
      const denied =
        cn && document.body?.textContent.includes("建议您直接访问NBA全球官网");
      const ad =
        document.querySelector(
          ".vjs-ad-playing,.jw-flag-ads,.prism-advertisement.active",
        ) || /广告剩余|广告倒计时/.test(surface?.textContent || "");
      if (ad) {
        fail(true);
        return;
      }
      if ((!cn && !global) || denied || v?.error || (!active && ++ticks > 80)) {
        fail();
        return;
      }
      if (global && !active) {
        const reject = [...document.querySelectorAll("button")].find((b) =>
          /^(Reject Advertising Cookies|Reject All|Reject All Cookies|Decline All)$/i.test(
            b.textContent.trim(),
          ),
        );
        if (reject && reject.getBoundingClientRect().width) reject.click();
        if (!tapped && ticks > 12 && (!v || v.paused)) {
          if (v) v.muted = true;
          tapped = nativePlay();
        }
        if (ticks === 40 && v && !v.currentSrc && v.paused) nativePlay();
      }
      if (!v || !surface) return;
      if (
        !tried &&
        v.paused &&
        (v.readyState >= 2 || (global && v.currentSrc))
      ) {
        tried = true;
        v.muted = true;
        Promise.resolve(v.play()).catch(() => {});
      }
      if (
        active ||
        !Number.isFinite(v.duration) ||
        v.currentTime < 0.1 ||
        !(v.getVideoPlaybackQuality().totalVideoFrames > 1)
      )
        return;
      if (
        expected &&
        (cn || !alternative) &&
        Math.abs(expected - v.duration) > 2
      ) {
        fail(true);
        return;
      }
      surface.classList.add("court-surface");
      root.setAttribute("data-court-playing", "");
      cover.style.display = "none";
      active = true;
    }, 250);
    return true;
  };
  if (!mount()) {
    const observer = new MutationObserver(() => {
      if (mount()) observer.disconnect();
    });
    observer.observe(document, { childList: true });
  }
})();
