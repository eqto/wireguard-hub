<script lang="ts">
  import { onMount } from "svelte";
  import { X, LoaderCircle, Plug } from "@lucide/svelte";
  import * as ServerService from "../../../bindings/wireguardhub/internal/server/service.js";
  import * as WireguardService from "../../../bindings/wireguardhub/internal/wireguard/service.js";
  import { unwrapResponse } from "../utils";

  let {
    server,
    onConnected,
    onClose,
  }: {
    server: any;
    onConnected: (serverID: string) => void;
    onClose: () => void;
  } = $props();

  let username = $state(server?.username || "");
  let authMethod = $state(server?.authMethod || "password");
  let password = $state(server?.password || "");
  let privateKey = $state(server?.privateKey || "");
  let passphrase = $state(server?.passphrase || "");
  let savePassword = $state(false);
  let connecting = $state(false);
  let testResult = $state<{ success: boolean; message: string } | null>(null);
  let usernameInput = $state<HTMLInputElement | null>(null);

  // If the server already has saved credentials, default the checkbox to on.
  onMount(async () => {
    usernameInput?.focus();
    if (server?.password || server?.privateKey) {
      savePassword = true;
    }
  });

  async function handleConnect() {
    if (!username) return;
    connecting = true;
    testResult = null;
    try {
      const creds = {
        id: server?.id || "",
        name: server?.name || "",
        host: server?.host || "",
        port: server?.port || 22,
        username: username,
        authMethod: authMethod,
        password: password,
        privateKey: privateKey,
        passphrase: passphrase,
        viaServerId: server?.viaServerId || "",
      };
      await ServerService.SetServerSessionCredentials(server.id, creds);
      const result = await WireguardService.GetStatus(server.id);
      unwrapResponse(result);
      if (savePassword) {
        await ServerService.UpdateServer(creds);
      }
      onConnected(server.id);
    } catch (e: any) {
      const msg = e?.message || String(e);
      testResult = { success: false, message: msg };
      try {
        await ServerService.ClearServerSessionCredentials(server.id);
      } catch {
        // ignore
      }
    } finally {
      connecting = false;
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
      <h2 class="modal-title">Connect to {server?.name || "Server"}</h2>
      <button onclick={onClose} class="close-btn">
        <X class="icon-lg" style="color: var(--text-secondary);" />
      </button>
    </div>

    <div class="modal-body">
      <p class="modal-description" style="color: var(--text-muted);">
        Enter credentials to connect to {server?.host}{server?.port && server.port !== 22 ? `:${server.port}` : ""}.
      </p>

      <div class="form-group">
        <label class="label">Username</label>
        <input
          bind:this={usernameInput}
          bind:value={username}
          type="text"
          placeholder="root"
          class="input"
        />
      </div>

      <div class="form-group">
        <label class="label">Auth Method</label>
        <div class="radio-row">
          <label class="radio-label">
            <input type="radio" bind:group={authMethod} value="password" />
            <span style="color: var(--text-primary);">Password</span>
          </label>
          <label class="radio-label">
            <input type="radio" bind:group={authMethod} value="key" />
            <span style="color: var(--text-primary);">Private Key</span>
          </label>
        </div>
      </div>

      {#if authMethod === "password"}
        <div class="form-group">
          <label class="label">Password</label>
          <input
            bind:value={password}
            type="password"
            placeholder="••••••••"
            class="input"
            onkeydown={(e) => e.key === "Enter" && handleConnect()}
          />
        </div>
      {:else}
        <div class="form-group">
          <label class="label">Private Key</label>
          <textarea
            bind:value={privateKey}
            placeholder="-----BEGIN OPENSSH PRIVATE KEY-----"
            rows="5"
            class="input input-mono"
          ></textarea>
        </div>
        <div class="form-group">
          <label class="label">Passphrase (optional)</label>
          <input
            bind:value={passphrase}
            type="password"
            placeholder="••••••••"
            class="input"
            onkeydown={(e) => e.key === "Enter" && handleConnect()}
          />
        </div>
      {/if}

      <div class="form-group">
        <label class="checkbox-label">
          <input type="checkbox" bind:checked={savePassword} />
          <span style="color: var(--text-primary);">Save password</span>
        </label>
      </div>

      {#if testResult}
        <div
          class="test-result"
          style={testResult.success
            ? "background-color: rgba(22,163,74,0.1); color: var(--success);"
            : "background-color: rgba(220,38,38,0.1); color: var(--danger);"}
        >
          {testResult.message}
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
      <button
        onclick={handleConnect}
        disabled={connecting || !username}
        class="btn btn-primary"
      >
        {#if connecting}
          <LoaderCircle class="icon spin" />
        {:else}
          <Plug class="icon" />
        {/if}
        Connect
      </button>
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

  .modal-description {
    font-size: 13px;
    margin-bottom: 16px;
    line-height: 1.5;
  }

  .form-group {
    margin-bottom: 16px;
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

  .radio-row {
    display: flex;
    gap: 16px;
  }

  .radio-label {
    display: flex;
    align-items: center;
    gap: 6px;
    cursor: pointer;
    font-size: 14px;
  }

  .checkbox-label {
    display: flex;
    align-items: center;
    gap: 8px;
    cursor: pointer;
    font-size: 14px;
  }

  .modal-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 16px 24px;
    border-top: 1px solid var(--border);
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

  .icon {
    width: 16px;
    height: 16px;
  }

  .icon-lg {
    width: 20px;
    height: 20px;
  }

  .spin {
    animation: spin 1s linear infinite;
  }

  .test-result {
    padding: 12px;
    border-radius: 8px;
    font-size: 13px;
    margin-top: 8px;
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
