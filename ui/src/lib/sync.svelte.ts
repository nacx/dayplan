/**
 * Copyright 2026 Ignasi Barrera
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */
// The sync panel's state (docs/adr/0036-hub-mode-and-sync-control.md): this device's sync status
// from WatchSyncStatus, kept current with a resubscribing stream, and the panel's commands, each
// of which applies the status it returns at once (never waiting for the stream).
import { Code, ConnectError } from "@connectrpc/connect";
import type {
  CreatePairingLinkResponse,
  DiscoveredWorker,
  SyncDevice,
  SyncStatus,
} from "../gen/dayplan/v1/sync_control_pb";
import type { SyncClient } from "./api/sync";
import { errors } from "./errors.svelte";

/** The stream's resubscribe delays: from MIN, doubling, up to MAX. */
const MIN_RETRY_MS = 1_000;
const MAX_RETRY_MS = 30_000;

/** What the workers found on the local network are, and why browsing fails ("" while it works). */
export interface Discovery {
  workers: DiscoveredWorker[];
  error: string;
}

export class SyncState {
  /** The current status; undefined until the first one arrives. */
  status = $state<SyncStatus | undefined>(undefined);

  readonly #client: SyncClient;
  #abort: AbortController | undefined;
  #retry: ReturnType<typeof setTimeout> | undefined;

  constructor(client: SyncClient) {
    this.#client = client;
  }

  /** Starts watching the status. */
  start(): void {
    this.stop();
    const abort = new AbortController();
    this.#abort = abort;
    void this.#watch(abort.signal, MIN_RETRY_MS);
  }

  /** Stops watching. */
  stop(): void {
    this.#abort?.abort();
    this.#abort = undefined;
    clearTimeout(this.#retry);
  }

  async #watch(signal: AbortSignal, delay: number): Promise<void> {
    try {
      for await (const res of this.#client.watchSyncStatus({}, { signal })) {
        if (res.status) this.status = res.status;
        delay = MIN_RETRY_MS;
      }
    } catch (err) {
      if (signal.aborted) return;
      errors.warn(err, "watch the sync status");
    }
    if (signal.aborted) return;
    this.#retry = setTimeout(
      () => void this.#watch(signal, Math.min(delay * 2, MAX_RETRY_MS)),
      delay,
    );
  }

  /** Runs a command that answers with the new status, and applies it. */
  async #command(run: () => Promise<{ status?: SyncStatus }>): Promise<void> {
    const res = await run();
    if (res.status) this.status = res.status;
  }

  becomeHub(): Promise<void> {
    return this.#command(() => this.#client.becomeHub({}));
  }

  /** Joins with a pairing or setup link; the caller shows a failure in place (joinError). */
  join(link: string): Promise<void> {
    return this.#command(() => this.#client.joinWorker({ link }));
  }

  createPairingLink(): Promise<CreatePairingLinkResponse> {
    return this.#client.createPairingLink({});
  }

  /** Every device paired with this hub, reading every page. */
  async devices(): Promise<SyncDevice[]> {
    const out: SyncDevice[] = [];
    let pageToken = "";
    do {
      const res = await this.#client.listSyncDevices({ pageToken });
      out.push(...res.devices);
      pageToken = res.nextPageToken;
    } while (pageToken);
    return out;
  }

  async revoke(deviceId: string): Promise<void> {
    await this.#client.revokeSyncDevice({ deviceId });
  }

  setPort(port: number): Promise<void> {
    return this.#command(() => this.#client.setHubPort({ port }));
  }

  setAddresses(addresses: string[]): Promise<void> {
    return this.#command(() => this.#client.setHubAddresses({ addresses }));
  }

  stopHub(): Promise<void> {
    return this.#command(() => this.#client.stopHub({}));
  }

  startHub(): Promise<void> {
    return this.#command(() => this.#client.startHub({}));
  }

  reset(): Promise<void> {
    return this.#command(() => this.#client.resetSync({}));
  }

  /**
   * Watches the workers found on the local network while `signal` lasts (the Join view is open),
   * calling `on` with each set. Failures of the stream itself are reported once and end it.
   */
  async discover(signal: AbortSignal, on: (d: Discovery) => void): Promise<void> {
    try {
      for await (const res of this.#client.watchDiscoveredWorkers({}, { signal })) {
        on({ workers: res.workers, error: res.discoveryError });
      }
    } catch (err) {
      if (!signal.aborted && !(err instanceof ConnectError && err.code === Code.Canceled)) {
        errors.warn(err, "watch the local network");
      }
    }
  }
}
