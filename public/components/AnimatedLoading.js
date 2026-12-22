class AnimatedLoading extends HTMLElement {
    connectedCallback() {
        const { elements = 1, width = "100px", height = "10px" } = this.dataset;
        for (let i = 0; i < elements; i++) {
            const box = document.createElement("div");
            box.className = "loading-wave";
            Object.assign(box.style, { width, height, margin: "10px", display: "inline-block" });
            this.appendChild(box);
        }
    }
}

customElements.define("animated-loading", AnimatedLoading);
