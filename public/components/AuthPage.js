import Router from "../services/Router.js";
import Store from "../services/Store.js";
import { showError } from "../services/ErrorDialog.js";

// Shared by the login and register pages, which set `template` and `submit`.
export default class AuthPage extends HTMLElement {
    connectedCallback() {
        this.replaceChildren(document.getElementById(this.template).content.cloneNode(true));
        this.querySelector("form").addEventListener("submit", async (event) => {
            event.preventDefault();
            const button = this.querySelector("button");
            button.disabled = true;
            try {
                const { jwt } = await this.submit(Object.fromEntries(new FormData(event.target)));
                Store.jwt = jwt;
                Router.go("/account");
            } catch (e) {
                console.error(e);
                // Errors without a status never reached the server.
                showError(e.status ? e.message : "We couldn't reach the server. Please try again.");
            } finally {
                button.disabled = false;
            }
        });
    }
}
