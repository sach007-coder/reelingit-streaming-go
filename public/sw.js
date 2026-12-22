// Keeps the app usable offline: always tries the network first and falls back to the last saved copy.
const CACHE = "reelingit";

// Everything needed to start the app and show the home page.
const APP_FILES = [
    "/",
    "/api/movies/top",
    "/api/movies/random",
    "/app.webmanifest",
    "/styles.css",
    "/images/generic_actor.jpg",
    "/images/icon.png",
    "/images/logo.png",
    "/app.js",
    "/components/AccountPage.js",
    "/components/AnimatedLoading.js",
    "/components/AuthPage.js",
    "/components/CollectionPage.js",
    "/components/HomePage.js",
    "/components/LoginPage.js",
    "/components/MovieDetailsPage.js",
    "/components/MovieItem.js",
    "/components/MoviesPage.js",
    "/components/RegisterPage.js",
    "/components/YouTubeEmbed.js",
    "/services/API.js",
    "/services/ErrorDialog.js",
    "/services/Passkeys.js",
    "/services/Router.js",
    "/services/Routes.js",
    "/services/Store.js",
];

self.addEventListener("install", (event) => {
    self.skipWaiting();
    event.waitUntil(caches.open(CACHE).then((cache) =>
        cache.addAll(APP_FILES.map((url) => new Request(url, { cache: "reload" })))));
});

self.addEventListener("activate", (event) => event.waitUntil(self.clients.claim()));

self.addEventListener("fetch", (event) => {
    const { request } = event;
    const { origin, pathname } = new URL(request.url);
    // Posters and trailers come from other sites, and account data must never stay on a shared computer.
    if (request.method !== "GET" || origin !== location.origin || /^\/api\/(account|passkey)/.test(pathname)) return;
    event.respondWith(networkFirst(event, pathname));
});

async function networkFirst(event, pathname) {
    const { request } = event;
    const cache = await caches.open(CACHE);
    try {
        const response = await fetch(request);
        if (response.ok) {
            event.waitUntil(cache.put(request, response.clone()));
            // This page arrived with its movie filled in, so save the data too for opening it from a link.
            if (request.mode === "navigate" && /^\/movies\/\d+$/.test(pathname)) {
                event.waitUntil(cache.add(`/api${pathname}`).catch(() => {}));
            }
        }
        return response;
    } catch {
        const saved = await cache.match(request);
        if (saved) return saved;
        // The home page is the same app, and its router shows the right page for the URL.
        if (request.mode === "navigate") return cache.match("/");
        return Response.error();
    }
}
