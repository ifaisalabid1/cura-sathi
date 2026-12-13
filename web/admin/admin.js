// The CSP build of Alpine runs without eval, so the Content-Security-Policy
// can stay strict. It allows only simple expressions in HTML attributes.
import Alpine from "@alpinejs/csp";
import "htmx.org";

window.Alpine = Alpine;
Alpine.start();
