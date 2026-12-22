import "./components/AnimatedLoading.js";
import "./components/YouTubeEmbed.js";
import Router from "./services/Router.js";

// Module scripts run after the HTML is parsed, so the page is ready here.
Router.init();

document.getElementById("search").addEventListener("submit", (event) => {
    event.preventDefault();
    Router.go(`/movies?${new URLSearchParams(new FormData(event.target))}`);
});

// Missing in browsers without support and on plain http outside localhost.
navigator.serviceWorker?.register("/sw.js");
