// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from "vite-plus/test";
import { flushSync, mount, unmount } from "svelte";
import SessionItem from "./SessionItem.svelte";
import { copyToClipboard } from "../../utils/clipboard.js";

vi.mock("../../utils/clipboard.js", () => ({
  copyToClipboard: vi.fn().mockResolvedValue(true),
}));

let component: ReturnType<typeof mount> | undefined;

afterEach(() => {
  if (component) unmount(component);
  component = undefined;
  document.body.innerHTML = "";
});

describe("SessionItem identity", () => {
  it("renders the session label and entrypoint badge", () => {
    component = mount(SessionItem, {
      target: document.body,
      props: {
        session: {
          id: "custom-label",
          project: "project",
          machine: "local",
          agent: "claude",
          agent_label: "Claude Triage",
          entrypoint: "sdk-cli",
          first_message: "Inspect the issue",
          started_at: "2024-01-01T00:00:00Z",
          ended_at: "2024-01-01T00:01:00Z",
          created_at: "2024-01-01T00:00:00Z",
          message_count: 1,
          user_message_count: 1,
        },
      },
    });
    flushSync();

    expect(document.querySelector(".agent-tag")?.textContent).toBe("Claude Triage");
    expect(document.querySelector(".entrypoint-tag")?.textContent).toBe("sdk-cli");
  });

  it("suppresses the default cli entrypoint badge", () => {
    component = mount(SessionItem, {
      target: document.body,
      props: {
        session: {
          id: "default-entrypoint",
          project: "project",
          machine: "local",
          agent: "claude",
          entrypoint: "cli",
          first_message: "Inspect the issue",
          started_at: "2024-01-01T00:00:00Z",
          ended_at: "2024-01-01T00:01:00Z",
          created_at: "2024-01-01T00:00:00Z",
          message_count: 1,
          user_message_count: 1,
        },
      },
    });
    flushSync();

    expect(document.querySelector(".agent-tag")?.textContent).toBe("Claude");
    expect(document.querySelector(".entrypoint-tag")).toBeNull();
  });
});

describe("SessionItem context menu", () => {
  it("copies the raw agent session ID and closes the menu", () => {
    vi.mocked(copyToClipboard).mockClear();
    component = mount(SessionItem, {
      target: document.body,
      props: {
        session: {
          id: "claude:raw-agent-session-id",
          project: "project",
          machine: "local",
          agent: "claude",
          first_message: "Inspect the issue",
          started_at: "2024-01-01T00:00:00Z",
          ended_at: "2024-01-01T00:01:00Z",
          created_at: "2024-01-01T00:00:00Z",
          message_count: 1,
          user_message_count: 1,
        },
      },
    });
    flushSync();

    const row = document.querySelector<HTMLElement>(".session-item");
    expect(row).not.toBeNull();
    row!.dispatchEvent(
      new MouseEvent("contextmenu", {
        bubbles: true,
        cancelable: true,
        clientX: 12,
        clientY: 24,
      }),
    );
    flushSync();

    const copyButton = Array.from(
      document.querySelectorAll<HTMLButtonElement>(".context-menu-item"),
    ).find((button) => button.textContent?.trim() === "Copy session ID");
    expect(copyButton).not.toBeUndefined();
    copyButton!.click();
    flushSync();

    expect(copyToClipboard).toHaveBeenCalledWith("raw-agent-session-id");
    expect(document.querySelector(".context-menu")).toBeNull();
  });
});
