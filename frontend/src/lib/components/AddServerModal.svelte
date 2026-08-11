<script lang="ts">
  import { X, LoaderCircle } from "@lucide/svelte";
  import { servers } from "../stores/servers";

  let {
    server = null,
    onSave,
    onOpen,
    onClose,
  }: {
    server?: any;
    onSave: (data: any) => void;
    onOpen: (data: any) => void;
    onClose: () => void;
  } = $props();

  let name = $state(server?.name || "");
  let host = $state(server?.host || "");
  let port = $state(server?.port || 22);
  let viaServerId = $state(server?.viaServerId || "");
  let saving = $state(false);

  // Credential fields are kept in hidden state (not shown in this modal) so
  // editing a server preserves any previously saved credentials. Credentials
  // are collected at connect time via the CredentialDialog.
  let username = $state(server?.username || "");
  let authMethod = $state(server?.authMethod || "password");
  let password = $state(server?.password || "");
  let privateKey = $state(server?.privateKey || "");
  let passphrase = $state(server?.passphrase || "");

  // Candidates for jump host: exclude the server being edited and servers that
  // themselves use a jump host (single-hop constraint). Backend still validates.
  let jumpCandidates = $derived(
    ($servers || []).filter((s) => s.id !== server?.id && !s.viaServerId),
  );

  function buildData() {
    return {
      id: server?.id || "",
      name: name,
      host: host,
      port: Number(port),
      username: username,
      authMethod: authMethod,
      password: password,
      privateKey: privateKey,
      passphrase: passphrase,
      viaServerId: viaServerId,
    };
  }

  async function handleSave() {
    if (!name || !host) return;
    saving = true;
    try {
      onSave(buildData());
    } finally {
      saving = false;
    }
  }

  async function handleOpen() {
    if (!name || !host) return;
    saving = true;
    try {
      onOpen(buildData());
    } finally {
      saving = false;
    }
  }
</script>

<div
  class="modal-overlay"
  onkeydown={(e) => e.key === "Escape" && onClose()}
  role="button"
  tabindex="0"
>
  <div
    class="modal"
    onclick={(e) => e.stopPropagation()}
    role="dialog"
    tabindex="0"
  >
    <div class="modal-header">
      <h2 class="modal-title">
        {server ? "Edit Server" : "Add Server"}
      </h2>
      <button onclick={onClose} class="close-btn">
        <X class="icon-lg" style="color: var(--text-secondary);" />
      </button>
    </div>

    <div class="modal-body">
      <div class="form-group">
        <label class="label">Name</label>
        <input
          bind:value={name}
          type="text"
          placeholder="My VPN Server"
          class="input"
        />
      </div>

      <div class="form-row">
        <div class="form-group form-grow">
          <label class="label">Hostname or IP Address</label>
          <input
            bind:value={host}
            type="text"
            placeholder="192.168.1.1"
            class="input"
          />
        </div>
        <div class="form-group form-fixed-96">
          <label class="label">Port</label>
          <input
            bind:value={port}
            type="number"
            placeholder="22"
            class="input"
          />
        </div>
      </div>

      {#if jumpCandidates.length > 0}
        <div class="form-group">
          <label class="label">Connect via (optional)</label>
          <select bind:value={viaServerId} class="input">
            <option value="">Direct connection</option>
            {#each jumpCandidates as candidate (candidate.id)}
              <option value={candidate.id}>{candidate.name}</option>
            {/each}
          </select>
        </div>
      {/if}
    </div>

    <div class="modal-footer">
      <button
        onclick={onClose}
        class="btn-text"
        style="color: var(--text-secondary);"
      >
        Cancel
      </button>
      <div class="footer-actions">
        <button
          onclick={handleSave}
          disabled={!name || !host || saving}
          class="btn btn-secondary"
        >
          {#if saving}
            <LoaderCircle class="icon spin" />
          {/if}
          Save
        </button>
        <button
          onclick={handleOpen}
          disabled={!name || !host || saving}
          class="btn btn-primary"
        >
          {#if saving}
            <LoaderCircle class="icon spin" />
          {/if}
          Open
        </button>
      </div>
    </div>
  </div>
</div>

<style lang="scss">
  .modal-overlay {
    position: fixed;
    inset: 0;
    background-color: rgba(0, 0, 0, 0.5);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 100;
  }

  .modal {
    background-color: var(--bg-primary);
    border-radius: 12px;
    width: 100%;
    max-width: 440px;
    max-height: 90vh;
    overflow-y: auto;
    box-shadow: 0 10px 40px rgba(0, 0, 0, 0.3);
  }

  .modal-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 20px 24px;
    border-bottom: 1px solid var(--border);
  }

  .modal-title {
    font-size: 18px;
    font-weight: 600;
    color: var(--text-primary);
  }

  .close-btn {
    background: transparent;
    border: none;
    cursor: pointer;
    padding: 4px;
    border-radius: 6px;
    display: flex;
    align-items: center;
    justify-content: center;

    &:hover {
      background-color: var(--bg-tertiary);
    }
  }

  .modal-body {
    padding: 24px;
  }

  .form-group {
    margin-bottom: 16px;
  }

  .form-row {
    display: flex;
    gap: 12px;
  }

  .form-grow {
    flex: 1;
  }

  .form-fixed-96 {
    width: 96px;
    flex-shrink: 0;
  }

  .label {
    display: block;
    font-size: 13px;
    font-weight: 500;
    margin-bottom: 6px;
    color: var(--text-secondary);
  }

  .input {
    width: 100%;
    padding: 8px 12px;
    border: 1px solid var(--border);
    border-radius: 8px;
    font-size: 14px;
    background-color: var(--bg-secondary);
    color: var(--text-primary);
    outline: none;
    transition: border-color 0.15s;

    &:focus {
      border-color: var(--accent);
    }
  }

  .input-mono {
    font-family: var(--font-mono, monospace);
  }

  .modal-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 16px 24px;
    border-top: 1px solid var(--border);
  }

  .footer-actions {
    display: flex;
    gap: 8px;
  }

  .btn-text {
    padding: 8px 16px;
    border: none;
    border-radius: 8px;
    font-size: 14px;
    font-weight: 500;
    background: transparent;
    cursor: pointer;
  }

  .btn {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 8px 16px;
    border: none;
    border-radius: 8px;
    font-size: 14px;
    font-weight: 500;
    cursor: pointer;
    transition: opacity 0.15s;

    &:disabled {
      opacity: 0.5;
      cursor: not-allowed;
    }
  }

  .btn-primary {
    background-color: var(--accent);
    color: white;
  }

  .btn-secondary {
    background-color: var(--bg-tertiary);
    color: var(--text-primary);
  }

  .icon {
    width: 16px;
    height: 16px;
  }

  .icon-lg {
    width: 20px;
    height: 20px;
  }

  .icon-sm {
    width: 14px;
    height: 14px;
  }

  .spin {
    animation: spin 1s linear infinite;
  }

  @keyframes spin {
    from {
      transform: rotate(0deg);
    }
    to {
      transform: rotate(360deg);
    }
  }
</style>
