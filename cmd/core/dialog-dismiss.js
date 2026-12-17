// Light dismissal for engines without native closedby support.
(() => {
  if (!globalThis.HTMLDialogElement || "closedBy" in HTMLDialogElement.prototype) return;
  let start;
  function backdrop(event) {
    const dialog = event.target;
    if (!(dialog instanceof HTMLDialogElement) || !dialog.open ||
        dialog.getAttribute("closedby") !== "any") return;
    const box = dialog.getBoundingClientRect();
    if (event.clientX < box.left || event.clientX >= box.right ||
        event.clientY < box.top || event.clientY >= box.bottom) return dialog;
  }
  document.addEventListener("pointerdown", event => {
    start = event.isPrimary && event.button === 0 ? backdrop(event) : undefined;
  }, true);
  document.addEventListener("pointercancel", () => { start = undefined; }, true);
  document.addEventListener("click", event => {
    const dialog = start;
    start = undefined;
    if (!dialog || backdrop(event) !== dialog) return;
    if (dialog.requestClose) dialog.requestClose();
    else if (dialog.dispatchEvent(new Event("cancel", { cancelable: true }))) dialog.close();
  }, true);
})();
