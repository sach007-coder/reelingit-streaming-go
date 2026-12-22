const API = {
    baseURL: "/api/",
    getTopMovies: () => API.fetch("movies/top"),
    getRandomMovies: () => API.fetch("movies/random"),
    getMovieById: (id) => API.fetch(`movies/${id}`),
    // Throws on failure so each page can decide what to show.
    fetch: async (service) => {
        const response = await fetch(API.baseURL + service);
        if (!response.ok) {
            throw new Error((await response.text()).trim());
        }
        return response.json();
    },
};

export default API;
