export function showError(message) {
    const dialog = document.getElementById("alert-modal");
    dialog.querySelector("p").textContent = message;
    if (!dialog.open) dialog.showModal();
}
