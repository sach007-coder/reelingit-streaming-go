import { routes } from "./Routes.js";
import Store from "./Store.js";

const Router = {
    init: () => {
        // One listener on the document also covers links that components add later.
        document.addEventListener("click", (event) => {
            const link = event.target.closest("a.navlink");
            // Leave "open in new tab" clicks to the browser.
            if (!link || event.metaKey || event.ctrlKey || event.shiftKey) return;
            event.preventDefault();
            Router.go(link.getAttribute("href"));
        });
        window.addEventListener("popstate", () => Router.render());
        // Movie pages arrive from the server with their content, so keep it.
        if (!document.querySelector("main").firstElementChild) Router.render();
    },
    go: (url) => {
        history.pushState(null, "", url);
        window.scrollTo(0, 0);
        Router.render();
    },
    // Shows the page that matches the current URL.
    render: () => {
        let page;
        for (const { path, component, loggedIn } of routes) {
            const match = path.exec(location.pathname);
            if (match) {
                if (loggedIn && !Store.loggedIn) {
                    // Replace the URL, so Back does not return here and redirect again.
                    history.replaceState(null, "", "/account/login");
                    return Router.render();
                }
                page = new component();
                page.params = match.slice(1);
                break;
            }
        }
        if (!page) {
            page = document.createElement("h2");
            page.textContent = "Page not found";
        }

        const update = () => {
            document.title = "ReelingIt - Movies";
            document.querySelector("main").replaceChildren(page);
        };
        if (document.startViewTransition) {
            // Navigating again cancels the animation, which is fine: the page update still runs.
            document.startViewTransition(update).ready.catch(() => {});
        } else {
            update();
        }
    },
};

export default Router;
