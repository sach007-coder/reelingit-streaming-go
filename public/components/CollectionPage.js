import API from "../services/API.js";
import { renderMovies } from "./MovieItem.js";

const titles = { favorites: "Your Favorites", watchlist: "Your Watchlist" };

// Shows either list; the router passes its name from the URL.
export default class CollectionPage extends HTMLElement {
    async connectedCallback() {
        this.replaceChildren(document.getElementById("template-collection").content.cloneNode(true));
        const [collection] = this.params;
        this.querySelector("h2").textContent = titles[collection];

        const ul = this.querySelector("ul");
        try {
            const movies = await API.getCollection(collection);
            if (movies.length) renderMovies(ul, movies);
            else ul.textContent = "Nothing here yet. Open a movie to add it.";
        } catch (e) {
            console.error(e);
            ul.textContent = "We couldn't load this list. Please try again later.";
        }
    }
}

customElements.define("collection-page", CollectionPage);
