import API from "../services/API.js";
import Passkeys, { passkeysSupported } from "../services/Passkeys.js";
import AuthPage from "./AuthPage.js";

export default class LoginPage extends AuthPage {
    template = "template-login";
    submit = API.authenticate;

    connectedCallback() {
        super.connectedCallback();
        const button = this.querySelector("#passkey-login");
        button.hidden = !passkeysSupported;
        button.addEventListener("click", () => this.logIn(button, Passkeys.authenticate));
    }
}

customElements.define("login-page", LoginPage);
