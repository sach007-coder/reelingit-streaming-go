import API from "../services/API.js";
import { showError } from "../services/ErrorDialog.js";
import Passkeys, { passkeysSupported } from "../services/Passkeys.js";
import Router from "../services/Router.js";
import Store from "../services/Store.js";

export default class AccountPage extends HTMLElement {
    async connectedCallback() {
        this.replaceChildren(document.getElementById("template-account").content.cloneNode(true));
        this.querySelector("#logout").addEventListener("click", () => {
            Store.jwt = null;
            Router.go("/");
        });
        this.setupPasskeyButton(this.querySelector("#add-passkey"));
        try {
            const { name, email } = await API.getAccount();
            this.querySelector("h2").textContent = `Hello, ${name}`;
            this.querySelector("p").textContent = email;
        } catch (e) {
            console.error(e);
            this.querySelector("p").textContent = "We couldn't load your account. Please try again later.";
        }
    }

    setupPasskeyButton(button) {
        button.hidden = !passkeysSupported;
        button.addEventListener("click", async () => {
            button.disabled = true;
            try {
                await Passkeys.register();
                button.textContent = "Passkey added";
            } catch (e) {
                console.error(e);
                showError(e);
                button.disabled = false;
            }
        });
    }
}

customElements.define("account-page", AccountPage);
