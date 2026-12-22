class MovieItem extends HTMLElement {
    constructor(movie) {
        super();
        this.movie = movie;
    }

    connectedCallback() {
        const { id, title, release_year, poster_url } = this.movie;
        this.innerHTML = `
            <a class="navlink">
                <article>
                    <img loading="lazy">
                    <p></p>
                </article>
            </a>`;
        // Movie data goes in as text and properties, never as HTML, so it cannot inject code.
        this.querySelector("a").href = `/movies/${id}`;
        this.querySelector("p").textContent = release_year ? `${title} (${release_year})` : title;
        const img = this.querySelector("img");
        img.alt = `${title} poster`;
        if (poster_url) img.src = poster_url;
    }
}

customElements.define("movie-item", MovieItem);

export function renderMovies(ul, movies) {
    ul.replaceChildren(...movies.map((movie) => {
        const li = document.createElement("li");
        li.appendChild(new MovieItem(movie));
        return li;
    }));
}
