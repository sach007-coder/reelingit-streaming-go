import AccountPage from "../components/AccountPage.js";
import CollectionPage from "../components/CollectionPage.js";
import HomePage from "../components/HomePage.js";
import LoginPage from "../components/LoginPage.js";
import MovieDetailsPage from "../components/MovieDetailsPage.js";
import MoviesPage from "../components/MoviesPage.js";
import RegisterPage from "../components/RegisterPage.js";

export const routes = [
    { path: /^\/$/, component: HomePage },
    { path: /^\/movies$/, component: MoviesPage },
    { path: /^\/movies\/(\d+)$/, component: MovieDetailsPage },
    { path: /^\/account\/register$/, component: RegisterPage },
    { path: /^\/account\/login$/, component: LoginPage },
    { path: /^\/account$/, component: AccountPage, loggedIn: true },
    { path: /^\/account\/(favorites|watchlist)$/, component: CollectionPage, loggedIn: true },
];
