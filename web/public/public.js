// Public pages work without this script. It adds carousels, quiet
// reveal-on-scroll motion and the enquiry form's check against spam.

// Swiper is only downloaded on pages that have a carousel.
const carousels = document.querySelectorAll("[data-carousel]");

if (carousels.length > 0) {
  import("./carousel.js").then(({ setUpCarousels }) =>
    setUpCarousels(carousels),
  );
}

// Cloudflare's check against spam is only downloaded once the form is on
// screen, after the page itself has loaded, or as soon as the visitor starts
// filling it in. It never competes with the page's own first paint.
const botCheck = document.querySelector("[data-turnstile]");

if (botCheck) {
  const form = botCheck.closest("form") ?? botCheck;
  let observer;
  let started = false;

  const load = () => {
    if (started) return;
    started = true;
    observer?.disconnect();

    // Turnstile calls this by name once its script has loaded.
    window.onTurnstileLoad = () => {
      window.turnstile.render(botCheck, {
        sitekey: botCheck.dataset.sitekey,
        action: botCheck.dataset.action,
        theme: botCheck.dataset.theme,
        size: botCheck.dataset.size,
      });
    };

    const script = document.createElement("script");
    script.src =
      "https://challenges.cloudflare.com/turnstile/v0/api.js?render=explicit&onload=onTurnstileLoad";
    script.async = true;
    document.head.append(script);
  };

  const loadAfterPage = () => {
    if (document.readyState === "complete") {
      load();
    } else {
      window.addEventListener("load", load, { once: true });
    }
  };

  form.addEventListener("focusin", load);

  if ("IntersectionObserver" in window) {
    observer = new IntersectionObserver((entries) => {
      if (entries.some((entry) => entry.isIntersecting)) loadAfterPage();
    });
    observer.observe(form);
  } else {
    loadAfterPage();
  }
}

// Content below the fold fades in as it scrolls into view. Content already in
// view is never hidden, so nothing flickers while the page loads.
const reducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)");

if (!reducedMotion.matches && "IntersectionObserver" in window) {
  const seen = new WeakSet();

  const observer = new IntersectionObserver(
    (entries) => {
      for (const entry of entries) {
        const first = !seen.has(entry.target);
        seen.add(entry.target);

        if (entry.isIntersecting) {
          entry.target.classList.remove("reveal-pending");
          observer.unobserve(entry.target);
        } else if (first) {
          entry.target.classList.add("reveal-pending");
        }
      }
    },
    { rootMargin: "0px 0px -8% 0px" },
  );

  for (const el of document.querySelectorAll(
    "[data-reveal], [data-reveal-stagger] > *",
  )) {
    observer.observe(el);
  }
}
