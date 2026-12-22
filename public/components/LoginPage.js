import API from "../services/API.js";
import AuthPage from "./AuthPage.js";

export default class LoginPage extends AuthPage {
    template = "template-login";
    submit = API.authenticate;
}

customElements.define("login-page", LoginPage);
