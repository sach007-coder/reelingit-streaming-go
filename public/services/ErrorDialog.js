// Takes a message, or an error from the API or a passkey prompt.
export function showError(error) {
    // The user closed the passkey prompt, so there is nothing to report.
    if (error.name === "NotAllowedError") return;

    const dialog = document.getElementById("alert-modal");
    dialog.querySelector("p").textContent = messageFor(error);
    if (!dialog.open) dialog.showModal();
}

function messageFor(error) {
    if (typeof error === "string") return error;
    if (error.status) return error.message; // the server's own message
    if (error.name === "InvalidStateError") return "This device already has a passkey for your account.";
    if (error instanceof DOMException) return "This device couldn't use a passkey.";
    return "We couldn't reach the server. Please try again.";
}
