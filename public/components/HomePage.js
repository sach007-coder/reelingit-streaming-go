import API from "../services/API.js";
import { renderMovies } from "./MovieItem.js";

export default class HomePage extends HTMLElement {
    connectedCallback() {
        this.replaceChildren(document.getElementById("template-home").content.cloneNode(true));
        this.load(API.getTopMovies, this.querySelector("#top-10 ul"));
        this.load(API.getRandomMovies, this.querySelector("#random ul"));
    }

    async load(getMovies, ul) {
        try {
            renderMovies(ul, await getMovies());
        } catch (e) {
            console.error(e);
            ul.textContent = "We couldn't load these movies. Please try again later.";
        }
    }
}

customElements.define("home-page", HomePage);
