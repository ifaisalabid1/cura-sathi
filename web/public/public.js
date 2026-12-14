// Public pages work without this script. It only adds carousels and quiet
// reveal-on-scroll motion.
import Swiper from "swiper";
import { A11y, Keyboard, Navigation } from "swiper/modules";

// Each [data-carousel] holds a .swiper, prev and next buttons, and a progress
// bar. Slide widths come from the stylesheet, hence slidesPerView "auto".
for (const root of document.querySelectorAll("[data-carousel]")) {
  const bar = root.querySelector("[data-carousel-progress] > span");

  new Swiper(root.querySelector(".swiper"), {
    modules: [A11y, Keyboard, Navigation],
    slidesPerView: "auto",
    spaceBetween: 24,
    watchOverflow: true,
    keyboard: { enabled: true, onlyInViewport: true },
    navigation: {
      prevEl: root.querySelector("[data-carousel-prev]"),
      nextEl: root.querySelector("[data-carousel-next]"),
      disabledClass: "is-disabled",
    },
    on: {
      // Shows how far through the slides the visitor is.
      progress(swiper, progress) {
        const visible = swiper.width / (swiper.virtualSize || swiper.width);
        const share = Math.min(1, visible + (1 - visible) * progress);
        bar?.style.setProperty("transform", `scaleX(${share})`);
      },
    },
  });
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
