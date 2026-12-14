import Swiper from "swiper";
import { A11y, Keyboard, Navigation } from "swiper/modules";

// setUpCarousels turns each [data-carousel] into a Swiper carousel. Each holds
// a .swiper, prev and next buttons, and a progress bar. Slide widths come from
// the stylesheet, hence slidesPerView "auto".
export function setUpCarousels(roots) {
  for (const root of roots) {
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
}
