import API from "../services/API.js";

export default class MovieDetailsPage extends HTMLElement {
    async connectedCallback() {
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
        else poster.remove();

        const trailer = this.querySelector("#trailer");
        if (movie.trailer_url) trailer.dataset.url = movie.trailer_url;
        else trailer.textContent = "No trailer available";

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
    }
}

customElements.define("movie-details-page", MovieDetailsPage);
