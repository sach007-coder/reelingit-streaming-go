import Store from "./Store.js";

const API = {
    baseURL: "/api/",
    getTopMovies: () => API.fetch("movies/top"),
    getRandomMovies: () => API.fetch("movies/random"),
    getMovieById: (id) => API.fetch(`movies/${id}`),
    getGenres: () => API.fetch("genres"),
    // Takes the page's query string (q, order, genre), which the API reads as is.
    searchMovies: (search) => API.fetch(`movies/search${search}`),
    register: (details) => API.fetch("account/register", { method: "POST", body: JSON.stringify(details) }),
    authenticate: (details) => API.fetch("account/authenticate", { method: "POST", body: JSON.stringify(details) }),
    getAccount: () => API.fetchLoggedIn("account"),
    // Throws on failure so each page can decide what to show.
    fetch: async (service, options) => {
        const response = await fetch(API.baseURL + service, options);
        if (!response.ok) {
            const error = new Error((await response.text()).trim());
            error.status = response.status;
            throw error;
        }
        return response.json();
    },
    // Sends the login token. If the server no longer accepts it, the user has to log in again.
    fetchLoggedIn: async (service, options) => {
        try {
            return await API.fetch(service, { ...options, headers: { Authorization: `Bearer ${Store.jwt}` } });
        } catch (e) {
            if (e.status === 401) {
                Store.jwt = null;
                location.replace("/account/login");
            }
            throw e;
        }
    },
};

export default API;
