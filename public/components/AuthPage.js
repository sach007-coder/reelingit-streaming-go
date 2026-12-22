import Router from "../services/Router.js";
import Store from "../services/Store.js";
import { showError } from "../services/ErrorDialog.js";

// Shared by the login and register pages, which set `template` and `submit`.
export default class AuthPage extends HTMLElement {
    connectedCallback() {
        this.replaceChildren(document.getElementById(this.template).content.cloneNode(true));
        this.querySelector("form").addEventListener("submit", (event) => {
            event.preventDefault();
            const details = Object.fromEntries(new FormData(event.target));
            this.logIn(event.submitter ?? this.querySelector("button"), () => this.submit(details));
        });
    }

    // Runs a request that returns a login token, with the button disabled meanwhile.
    async logIn(button, getToken) {
        button.disabled = true;
        try {
            const { jwt } = await getToken();
            Store.jwt = jwt;
            Router.go("/account");
        } catch (e) {
            console.error(e);
            showError(e);
        } finally {
            button.disabled = false;
        }
    }
}
