// Keeps the login token in localStorage so the user stays logged in after a refresh.
const Store = {
    get jwt() {
        return localStorage.getItem("jwt");
    },
    set jwt(token) {
        if (token) localStorage.setItem("jwt", token);
        else localStorage.removeItem("jwt");
    },
    get loggedIn() {
        return Store.jwt !== null;
    },
};

export default Store;
