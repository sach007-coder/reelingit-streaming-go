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
    getCollection: (collection) => API.fetchLoggedIn(`account/${collection}`),
    setSaved: (collection, movieId, saved) =>
        API.fetchLoggedIn(`account/${collection}/${movieId}`, { method: saved ? "PUT" : "DELETE" }),
    beginPasskeyRegistration: () => API.fetchLoggedIn("passkey/registration-begin", { method: "POST" }),
    endPasskeyRegistration: (passkey) =>
        API.fetchLoggedIn("passkey/registration-end", { method: "POST", body: JSON.stringify(passkey) }),
    beginPasskeyLogin: () => API.fetch("passkey/authentication-begin", { method: "POST" }),
    endPasskeyLogin: (passkey) => API.fetch("passkey/authentication-end", { method: "POST", body: JSON.stringify(passkey) }),
    // Throws on failure so each page can decide what to show.
    fetch: async (service, options) => {
        const response = await fetch(API.baseURL + service, options);
        if (!response.ok) {
            const error = new Error((await response.text()).trim());
            error.status = response.status;
            throw error;
        }
        return response.status === 204 ? null : response.json();
    },
    // Sends the login token and forgets it if the server no longer accepts it.
    fetchLoggedIn: async (service, options) => {
        try {
            return await API.fetch(service, { ...options, headers: { Authorization: `Bearer ${Store.jwt}` } });
        } catch (e) {
            if (e.status === 401) {
                Store.jwt = null;
                // Movie pages also work logged out, so only account pages need the login form now.
                if (location.pathname.startsWith("/account")) location.replace("/account/login");
            }
            throw e;
        }
    },
};

export default API;
