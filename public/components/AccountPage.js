import API from "../services/API.js";
import Router from "../services/Router.js";
import Store from "../services/Store.js";

export default class AccountPage extends HTMLElement {
    async connectedCallback() {
        this.replaceChildren(document.getElementById("template-account").content.cloneNode(true));
        this.querySelector("#logout").addEventListener("click", () => {
            Store.jwt = null;
            Router.go("/");
        });
        try {
            const { name, email } = await API.getAccount();
            this.querySelector("h2").textContent = `Hello, ${name}`;
            this.querySelector("p").textContent = email;
        } catch (e) {
            console.error(e);
            this.querySelector("p").textContent = "We couldn't load your account. Please try again later.";
        }
    }
}

customElements.define("account-page", AccountPage);
