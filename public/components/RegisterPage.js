import API from "../services/API.js";
import AuthPage from "./AuthPage.js";

export default class RegisterPage extends AuthPage {
    template = "template-register";
    submit = API.register;

    connectedCallback() {
        super.connectedCallback();
        const password = this.querySelector("#register-password");
        const confirm = this.querySelector("#register-password-confirm");
        const check = () => confirm.setCustomValidity(password.value === confirm.value ? "" : "Passwords don't match");
        password.addEventListener("input", check);
        confirm.addEventListener("input", check);
    }
}

customElements.define("register-page", RegisterPage);
