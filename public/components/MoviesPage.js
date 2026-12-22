import API from "../services/API.js";
import { showError } from "../services/ErrorDialog.js";
import { renderMovies } from "./MovieItem.js";

// Search text, genre and order live in the URL, so results can be refreshed, shared and undone with Back.
export default class MoviesPage extends HTMLElement {
    connectedCallback() {
        this.replaceChildren(document.getElementById("template-movies").content.cloneNode(true));

        const params = new URLSearchParams(location.search);
        const query = params.get("q")?.trim();
        this.querySelector("h2").textContent = query ? `Results for "${query}"` : "All movies";
        document.querySelector("#search input").value = query ?? "";

        const order = this.querySelector("#order");
        order.value = params.get("order") || "popularity";
        order.addEventListener("change", () => this.setFilter("order", order.value));

        const genre = this.querySelector("#genre");
        genre.addEventListener("change", () => this.setFilter("genre", genre.value));

        this.loadGenres(genre);
        this.loadMovies();
    }

    setFilter(name, value) {
        const params = new URLSearchParams(location.search);
        params.set(name, value);
        history.pushState(null, "", `/movies?${params}`);
        this.loadMovies();
    }

    async loadGenres(select) {
        try {
            const genres = await API.getGenres();
            select.append(...genres.map(({ id, name }) => new Option(name, id)));
            select.value = new URLSearchParams(location.search).get("genre") ?? "";
        } catch (e) {
            console.error(e);
            showError("We couldn't load the genre filter.");
        }
    }

    async loadMovies() {
        const search = location.search;
        const ul = this.querySelector("#movies-result");
        let movies;
        try {
            movies = await API.searchMovies(search);
        } catch (e) {
            console.error(e);
        }
        // Drop slow answers to a search the user has already changed.
        if (search !== location.search) return;

        if (!movies) ul.textContent = "We couldn't load these movies. Please try again later.";
        else if (movies.length === 0) ul.textContent = "No movies match your search.";
        else renderMovies(ul, movies);
    }
}

customElements.define("movies-page", MoviesPage);
