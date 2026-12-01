<script lang="ts">
  import type { DbMessage as Message } from "../../api/generated/index.js";
  import type { DbCallTiming as CallTiming, DbTurnTiming as TurnTiming } from "../../api/generated/index.js";
  import { formatTimestamp } from "../../utils/format.js";
  import { formatDuration } from "../../utils/duration.js";
  import { copyToClipboard } from "../../utils/clipboard.js";
  import { formatMessageForCopy } from "../../utils/copy-message.js";
  import { parseContent, enrichSegments } from "../../utils/content-parser.js";
  import { liveTick } from "../../stores/liveTick.svelte.js";
  import { sessionTiming } from "../../stores/sessionTiming.svelte.js";
  import ToolBlock from "./ToolBlock.svelte";
  import MessageLinkButton from "./MessageLinkButton.svelte";
  import ThinkingBlock from "./ThinkingBlock.svelte";
  import { collectSearchBlocks } from "../../search/block-text.js";
  import { inSessionSearch } from "../../stores/inSessionSearch.svelte.js";
  import { ui } from "../../stores/ui.svelte.js";
  import ParallelGroup from "./ParallelGroup.svelte";
  import { CopyButton } from "@kenn-io/kit-ui";
  import { displayToolName } from "../../utils/toolDisplay.js";
  import { ChevronRightIcon, WrenchIcon } from "../../icons.js";
  import { m } from "../../i18n/index.js";

  interface Props {
    messages: Message[];
    timestamp: string;
    searchable?: boolean;
    sortNewestFirst?: boolean;
    divider?: { ordinal: number; label: string };
  }

  let { messages, timestamp, searchable = false, sortNewestFirst = false, divider }: Props = $props();
  let copied = $state(false);
  let userCollapsed = $state(true);
  let overrideKey = $state("");
  let revealOrdinal = $derived(searchable ? (inSessionSearch.currentOrdinal ?? ui.selectedOrdinal) : null);
  let revealKey = $derived(`${inSessionSearch.navigationRevision}:${revealOrdinal}`);
  let collapsed = $derived(
    overrideKey === revealKey
      ? userCollapsed
      : revealOrdinal !== null && messages.some((message) => message.ordinal === revealOrdinal)
        ? false
        : userCollapsed,
  );

  function messageToolCount(message: Message): number {
    const structured = message.tool_calls?.length ?? 0;
    if (structured > 0) return structured;
    return enrichSegments(
      parseContent(message.content, message.has_tool_use, message.id, message.content_length),
      message.tool_calls,
    ).filter((segment) => segment.type === "tool").length;
  }

  let totalCalls = $derived(messages.reduce((n, message) => n + messageToolCount(message), 0));
  let label = $derived(m.tool_call_group_call_count({ count: totalCalls }));
  let displayMessages = $derived(sortNewestFirst ? [...messages].reverse() : messages);

  function soloDurationLabel(
    ct: CallTiming | undefined,
    turn: TurnTiming | undefined,
    msg: Message,
  ): string | undefined {
    if (ct?.duration_ms != null) return formatDuration(ct.duration_ms);
    if (sessionTiming.timing?.running && turn != null && turn.duration_ms == null) {
      const startMs = new Date(turn.started_at ?? msg.timestamp).getTime();
      const elapsed = Number.isNaN(startMs) ? 0 : Math.max(0, liveTick.now - startMs);
      return m.tool_call_group_running_duration({ duration: formatDuration(elapsed) });
    }
    return undefined;
  }

  function isRunningTurn(msg: Message): boolean {
    if (!sessionTiming.timing?.running) return false;
    const turn = sessionTiming.index.turnByMessage.get(msg.id);
    return turn != null && turn.duration_ms == null;
  }

  let copyTimer: ReturnType<typeof setTimeout>;
  async function handleCopy() {
    const combined = messages.map((message) => formatMessageForCopy(message)).join("\n\n");
    const ok = await copyToClipboard(combined);
    if (ok) {
      clearTimeout(copyTimer);
      copied = true;
      copyTimer = setTimeout(() => { copied = false; }, 1500);
    }
  }
</script>

<div class="tool-group">
  <div class="tool-group-header" class:expanded={!collapsed}>
    <button type="button" class="group-toggle" aria-expanded={!collapsed} onclick={() => {
      userCollapsed = !collapsed;
      overrideKey = revealKey;
    }}>
      <span class="group-chevron" class:open={!collapsed}><ChevronRightIcon size="12" aria-hidden="true" /></span>
      <span class="tool-icon"><WrenchIcon size="12" strokeWidth="2" aria-hidden="true" /></span>
      <span class="group-label">{label}</span>
    </button>
    <CopyButton
      class="group-copy"
      revealOnHover
      {copied}
      ariaLabel={m.tool_call_group_copy_tool_calls()}
      copiedAriaLabel={m.tool_call_group_copied_tool_calls()}
      title={m.tool_call_group_copy_tool_calls()}
      copiedTitle={m.tool_call_group_copied()}
      onclick={handleCopy}
    />
    <span class="group-timestamp">{formatTimestamp(timestamp, ui.alwaysShowYear)}</span>
  </div>
  {#if !collapsed}
  <div class="tool-group-body">
    {#each displayMessages as message (message.ordinal)}
      {#if divider?.ordinal === message.ordinal}
        <div class="read-progress-divider" role="separator" aria-label={m.read_progress_boundary()}>{divider.label}</div>
      {/if}
      {@const calls = message.tool_calls ?? []}
      {@const turn = sessionTiming.index.turnByMessage.get(message.id)}
      <div class="group-member" data-message-ordinal={message.ordinal}>
        <div class="member-link"><MessageLinkButton sessionId={message.session_id} ordinal={message.ordinal} /></div>
        {#if ui.isBlockVisible("thinking")}
          {#each collectSearchBlocks(message).filter((block) => block.kind === "thinking") as block (block.key)}
            <ThinkingBlock content={block.text} searchKey={searchable ? block.key : undefined} />
          {/each}
        {/if}
        {#if calls.length === 1}
          {@const soloCall = calls[0]!}
          <ToolBlock sessionId={message.session_id} ordinal={message.ordinal}
            toolCall={soloCall}
            content=""
            label={displayToolName(soloCall)}
            durationLabel={soloDurationLabel(
              sessionTiming.index.callByToolUseID.get(soloCall.tool_use_id ?? ""),
              turn,
              message,
            )}
            isRunning={isRunningTurn(message)}
            searchScope={searchable ? { ordinal: message.ordinal, callIdx: 0 } : undefined}
          />
        {:else if calls.length >= 2}
          <ParallelGroup sessionId={message.session_id} ordinal={message.ordinal}
            toolCalls={calls}
            callTimingByID={sessionTiming.index.callByToolUseID}
            isRunning={isRunningTurn(message)}
            searchOrdinal={searchable ? message.ordinal : undefined}
          />
        {:else}
          {#each enrichSegments(parseContent(message.content, message.has_tool_use, message.id, message.content_length), message.tool_calls).filter((s) => s.type === "tool") as seg, segIdx (`${message.id}-${segIdx}`)}
            <ToolBlock sessionId={message.session_id} ordinal={message.ordinal}
              content={seg.content}
              label={seg.label}
              toolCall={seg.toolCall}
              searchScope={searchable ? { ordinal: message.ordinal, callIdx: `seg${segIdx}` } : undefined}
            />
          {/each}
        {/if}
      </div>
    {/each}
  </div>
  {/if}
</div>

<style>
  .tool-group {
    border-left: var(--role-tool-bar-width) var(--role-tool-bar-style) var(--role-tool-accent);
    background: var(--tool-bg);
    border-radius: 0 var(--radius-md) var(--radius-md) 0;
    /* Same inline padding as a message card, so the header icon, tool rows,
       and timestamp line up with the role header and prose above. Layouts
       with other card padding override it in MessageList. */
    padding: 6px 16px;
  }
  :global(:root:not(.dark)) .tool-icon { color: color-mix(in srgb, var(--role-tool-accent) 65%, var(--text-primary)); }
  .tool-group-header { display: flex; align-items: center; gap: 8px; }
  .tool-group-header.expanded { margin-bottom: 2px; }
  .group-toggle { display: flex; align-items: center; gap: 8px; padding: 0; text-align: left; color: inherit; }
  .group-toggle:hover .group-label { color: var(--text-primary); }
  .group-chevron { display: flex; align-items: center; color: var(--text-muted); transition: transform 0.15s; }
  .group-chevron.open { transform: rotate(90deg); }
  .tool-icon { display: flex; align-items: center; flex-shrink: 0; color: var(--role-tool-ink); }
  .group-label { font-size: 12px; font-weight: 600; color: var(--text-secondary); }
  .group-timestamp { font-size: 12px; color: var(--text-muted); margin-left: auto; font-variant-numeric: tabular-nums; }
  .tool-group-header:hover :global(.group-copy.kit-copy-btn),
  .tool-group-header:focus-within :global(.group-copy.kit-copy-btn) { opacity: 1; }
  /* Consecutive tool rows touch and use the tighter row padding from
     ToolBlock, so a run of calls reads as one unit beside the prose. */
  .tool-group-body {
    display: flex; flex-direction: column; gap: 0;
    --tool-row-pad-block: 3px;
    --tool-row-copy-trim: -1px;
  }
  .group-member { position: relative; }
  .member-link { position: absolute; right: 100%; top: 0; }
  .group-member:hover > .member-link :global(.message-link-btn.kit-copy-btn),
  .group-member:focus-within > .member-link :global(.message-link-btn.kit-copy-btn) { opacity: 1; }
  /* Leave room for the tool input copy button and its margin. */
  :global(.layout-skim) .member-link { right: 34px; }
  .read-progress-divider {
    display: flex;
    align-items: center;
    gap: 8px;
    margin: 4px 0 6px;
    color: var(--accent-blue);
    font-size: 11px;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.06em;
  }
  .read-progress-divider::before,
  .read-progress-divider::after {
    content: "";
    height: 1px;
    flex: 1;
    background: color-mix(in srgb, var(--accent-blue) 35%, transparent);
  }
  .tool-group-body :global(.tool-block) { margin: 0; border-left: none; border-radius: 0; }
</style>
