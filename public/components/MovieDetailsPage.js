import API from "../services/API.js";
import { showError } from "../services/ErrorDialog.js";
import Router from "../services/Router.js";
import Store from "../services/Store.js";

export default class MovieDetailsPage extends HTMLElement {
    async connectedCallback() {
        // The server already filled in this page, so only the buttons need code.
        if (this.querySelector("#movie")) return this.setupSaveButtons(Number(this.dataset.movieId));

        this.innerHTML = `<animated-loading data-width="90%" data-height="300px"></animated-loading>`;
        try {
            this.render(await API.getMovieById(this.params[0]));
        } catch (e) {
            console.error(e);
            const message = document.createElement("h2");
            message.textContent = e.message === "Movie not found" ? e.message : "We couldn't load this movie. Please try again later.";
            this.replaceChildren(message);
        }
    }

    render(movie) {
        this.replaceChildren(document.getElementById("template-movie-details").content.cloneNode(true));
        // The user may already have moved to another page while this one loaded.
        if (this.isConnected) document.title = `${movie.title} - ReelingIt`;

        const setText = (selector, text) => this.querySelector(selector).textContent = text;
        setText("h2", movie.title);
        setText("h3", movie.tagline);
        setText("#overview", movie.overview);
        setText("#release-year", movie.release_year ?? "Unknown");
        setText("#score", `${movie.score.toFixed(1)} / 10`);
        setText("#language", movie.language);

        const poster = this.querySelector("header img");
        if (movie.poster_url) poster.src = movie.poster_url;

        const trailer = this.querySelector("#trailer");
        if (movie.trailer_url) trailer.dataset.url = movie.trailer_url;

        this.querySelector("#genres").replaceChildren(...movie.genres.map((genre) => {
            const li = document.createElement("li");
            li.textContent = genre.name;
            return li;
        }));

        this.querySelector("#cast").replaceChildren(...movie.casting.map((actor) => {
            const name = `${actor.first_name} ${actor.last_name}`;
            const li = document.createElement("li");
            li.innerHTML = `<img loading="lazy"><p></p>`;
            li.querySelector("img").alt = `Picture of ${name}`;
            li.querySelector("img").src = actor.image_url ?? "/images/generic_actor.jpg";
            li.querySelector("p").textContent = name;
            return li;
        }));

        this.setupSaveButtons(movie.id);
    }

    setupSaveButtons(movieId) {
        this.querySelectorAll("button[data-collection]").forEach((button) => this.setupSaveButton(button, movieId));
    }

    async setupSaveButton(button, movieId) {
        const { collection, label } = button.dataset;
        let saved = false;
        let busy = false;
        const show = () => button.textContent = `${saved ? "Remove from" : "Add to"} ${label}`;

        button.addEventListener("click", async () => {
            if (!Store.loggedIn) return Router.go("/account/login");
            if (busy) return;
            busy = true;
            try {
                await API.setSaved(collection, movieId, !saved);
                saved = !saved;
                show();
            } catch (e) {
                console.error(e);
                showError(e.status === 401 ? e.message : "We couldn't update your list. Please try again.");
            } finally {
                busy = false;
            }
        });

        if (!Store.loggedIn) return;
        busy = true;
        try {
            // shortcut: loads the whole list to check one movie, add an endpoint if lists grow to thousands
            saved = (await API.getCollection(collection)).some((movie) => movie.id === movieId);
            show();
        } catch (e) {
            console.error(e);
        } finally {
            busy = false;
        }
    }
}

customElements.define("movie-details-page", MovieDetailsPage);
