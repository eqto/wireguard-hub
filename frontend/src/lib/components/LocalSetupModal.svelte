<script lang="ts">
  import { onMount } from "svelte";
  import { X, LoaderCircle, ShieldCheck, ShieldAlert } from "@lucide/svelte";
  import * as ServerService from "../../../bindings/wireguardhub/internal/server/service.js";
  import * as WireguardService from "../../../bindings/wireguardhub/internal/wireguard/service.js";
  import { unwrapResponse } from "../utils";

  let {
    onSave,
    onConfigured,
    onClose,
  }: {
    onSave: () => void;
    onConfigured: () => void;
    onClose: () => void;
  } = $props();

  let username = $state("");
  let password = $state("");
  let savePassword = $state(false);
  let saving = $state(false);
  let testResult = $state<{ success: boolean; message: string } | null>(null);
  let configured = $state(false);
  let usernameInput = $state<HTMLInputElement | null>(null);

  // Platform detection: "windows" or "unix"
  let platform = $state<string>("unix");
  let isElevated = $state(false);
  let autoStartEnabled = $state(false);
  let relaunching = $state(false);

  onMount(async () => {
    try {
      const result = await ServerService.GetPlatform();
      platform = unwrapResponse(result) || "unix";
    } catch {
      // Default to unix if platform detection fails
    }

    if (platform === "windows") {
      // On Windows, check elevation status and autostart
      try {
        const cfgResult = await ServerService.GetLocalConfig();
        const cfg = unwrapResponse(cfgResult);
        configured = cfg?.configured ?? false;
        isElevated = cfg?.configured ?? false;
      } catch {
        // ignore
      }
      try {
        const result = await ServerService.IsAutoStartEnabled();
        autoStartEnabled = !!unwrapResponse(result);
      } catch {
        // ignore
      }
    } else {
      // On Unix, focus the username input
      usernameInput?.focus();
      try {
        const result = await ServerService.GetLocalConfig();
        const cfg = unwrapResponse(result);
        if (cfg) {
          username = cfg.username || "";
          configured = cfg.configured ?? false;
        }
      } catch {
        // ignore
      }
    }
  });

  async function handleSave() {
    if (platform === "windows") {
      // On Windows, "save" means connect (elevation is already checked)
      saving = true;
      testResult = null;
      try {
        const result = await WireguardService.GetStatus("local");
        unwrapResponse(result);
        onSave();
        onConfigured();
      } catch (e: any) {
        const msg = e?.message || String(e);
        testResult = { success: false, message: msg };
      } finally {
        saving = false;
      }
      return;
    }

    // Unix path: save sudo credentials
    if (!password) return;
    saving = true;
    testResult = null;
    try {
      await ServerService.SetLocalSessionCredentials(username, password);
      const result = await WireguardService.GetStatus("local");
      unwrapResponse(result);
      if (savePassword) {
        await ServerService.SaveLocalConfig({ username, password });
      }
      onSave();
      onConfigured();
    } catch (e: any) {
      const msg = e?.message || String(e);
      testResult = { success: false, message: msg };
      try {
        await ServerService.ClearLocalSessionCredentials();
      } catch {
        // ignore
      }
    } finally {
      saving = false;
    }
  }

  async function handleRelaunchAsAdmin() {
    relaunching = true;
    try {
      await ServerService.RelaunchAsAdmin();
      // The app will exit and relaunch, so this code may not execute
    } catch (e: any) {
      testResult = { success: false, message: e?.message || String(e) };
      relaunching = false;
    }
  }

  async function handleToggleAutoStart() {
    try {
      await ServerService.SetAutoStart(!autoStartEnabled);
      autoStartEnabled = !autoStartEnabled;
    } catch (e: any) {
      testResult = { success: false, message: e?.message || String(e) };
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
      <h2 class="modal-title">Local Management Setup</h2>
      <button onclick={onClose} class="close-btn">
        <X class="icon-lg" style="color: var(--text-secondary);" />
      </button>
    </div>

    <div class="modal-body">
      {#if platform === "windows"}
        <!-- Windows: Elevation-based setup -->
        <p class="modal-description" style="color: var(--text-muted);">
          WireguardHub needs administrator privileges to manage WireGuard
          tunnels on Windows.
        </p>

        {#if isElevated}
          <div
            class="elevation-status"
            style="background-color: rgba(22,163,74,0.1); color: var(--success);"
          >
            <ShieldCheck class="icon" />
            <span>Running as Administrator — ready to manage tunnels.</span>
          </div>

          <div class="form-group">
            <label class="checkbox-label">
              <input
                type="checkbox"
                bind:checked={autoStartEnabled}
                onchange={handleToggleAutoStart}
              />
              <span style="color: var(--text-primary);"
                >Start WireguardHub automatically on login</span
              >
            </label>
          </div>
        {:else}
          <div
            class="elevation-status"
            style="background-color: rgba(220,38,38,0.1); color: var(--danger);"
          >
            <ShieldAlert class="icon" />
            <span
              >Not running as Administrator. Click below to relaunch with
              elevated privileges.</span
            >
          </div>

          <button
            onclick={handleRelaunchAsAdmin}
            disabled={relaunching}
            class="btn btn-primary"
            style="width: 100%; margin-top: 12px;"
          >
            {#if relaunching}
              <LoaderCircle class="icon spin" />
            {:else}
              <ShieldCheck class="icon" />
            {/if}
            Relaunch as Administrator
          </button>
        {/if}
      {:else}
        <!-- Unix: Sudo credentials setup -->
        <p class="modal-description" style="color: var(--text-muted);">
          Configure sudo credentials for managing WireGuard on this machine.
        </p>

        <div class="form-group">
          <label class="label">Sudo Username</label>
          <input
            bind:this={usernameInput}
            bind:value={username}
            type="text"
            class="input"
          />
        </div>

        <div class="form-group">
          <label class="label">Sudo Password</label>
          <input
            bind:value={password}
            type="password"
            class="input"
            onkeydown={(e) => e.key === "Enter" && handleSave()}
          />
        </div>

        <div class="form-group">
          <label class="checkbox-label">
            <input type="checkbox" bind:checked={savePassword} />
            <span style="color: var(--text-primary);">Save password</span>
          </label>
        </div>
      {/if}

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

    {#if platform !== "windows" || isElevated}
      <div class="modal-footer">
        <div class="footer-actions">
          <button
            onclick={onClose}
            class="btn-text"
            style="color: var(--text-secondary);"
          >
            Cancel
          </button>
          <button
            onclick={handleSave}
            disabled={saving || (platform !== "windows" && !password)}
            class="btn btn-primary"
          >
            {#if saving}
              <LoaderCircle class="icon spin" />
            {/if}
            {platform === "windows" ? "Connect" : "Open"}
          </button>
        </div>
      </div>
    {/if}
  </div>
</div>

<style lang="scss">
  .modal-description {
    font-size: 13px;
    margin-bottom: 16px;
    line-height: 1.5;
  }

  .elevation-status {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 12px;
    border-radius: 8px;
    font-size: 13px;
    margin-bottom: 16px;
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

  .checkbox-label {
    display: flex;
    align-items: center;
    gap: 8px;
    cursor: pointer;
    font-size: 14px;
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
