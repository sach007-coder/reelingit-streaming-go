class YouTubeEmbed extends HTMLElement {
    static observedAttributes = ["data-url"];

    attributeChangedCallback() {
        const videoId = new URL(this.dataset.url).searchParams.get("v");
        const iframe = document.createElement("iframe");
        iframe.src = `https://www.youtube.com/embed/${encodeURIComponent(videoId)}`;
        iframe.title = "Movie trailer";
        iframe.width = "100%";
        iframe.height = "300";
        iframe.style.border = "0";
        iframe.allow = "encrypted-media; picture-in-picture; web-share";
        iframe.referrerPolicy = "strict-origin-when-cross-origin";
        iframe.allowFullscreen = true;
        this.replaceChildren(iframe);
    }
}

customElements.define("youtube-embed", YouTubeEmbed);
