import { useLayoutEffect, type ReactNode, type RefObject } from "react";
import { HubIcon } from "./hub-icon";
import { t } from "./pwa-language";
import "./modal.css";

type ModalProps = {
  dialog: RefObject<HTMLDialogElement | null>;
  heading: ReactNode;
  actions?: ReactNode;
  label?: string;
  labelledBy?: string;
  className?: string;
  onDismiss: () => void;
  onClose?: () => void;
  children: ReactNode;
};

// Keep native focus trapping. Every user dismissal goes through the caller's
// draft guard, while successful saves can still close the dialog directly.
export function Modal({
  dialog, heading, actions, label, labelledBy, className = "", onDismiss, onClose, children,
}: ModalProps) {
  useLayoutEffect(() => {
    const element = dialog.current;
    if (!element) return;
    const sync = () => document.documentElement.classList.toggle(
      "hub-modal-open", Boolean(document.querySelector("dialog.hub-modal[open]")),
    );
    const observer = new MutationObserver(sync);
    observer.observe(element, { attributeFilter: ["open"] });
    sync();
    return () => {
      observer.disconnect();
      queueMicrotask(sync);
    };
  }, [dialog]);

  return (
    <dialog
      ref={dialog}
      className={"hub-modal " + className}
      aria-label={label}
      aria-labelledby={labelledBy}
      onCancel={(event) => {
        event.preventDefault();
        onDismiss();
      }}
      onClose={onClose}
      closedby="any"
    >
      <div className="modal-bar">
        <div className="modal-heading">{heading}</div>
        {actions}
        <button type="button" className="modal-close modal-icon" aria-label={t("Close", "关闭")} onClick={onDismiss}>
          <HubIcon name="X" />
        </button>
      </div>
      <div className="modal-content">{children}</div>
    </dialog>
  );
}
