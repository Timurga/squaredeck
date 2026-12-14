// Calls into the Go side of the app (app/app.go). Inside the desktop app Wails
// exposes the Go methods on window.go.main.App; GoApp below mirrors them. In a plain browser (npm run dev)
// a fallback keeps the editor usable: files go through the browser, and
// validation and sending to the device are unavailable.

import type { Problem } from './types';

export interface FileResult {
  path: string;
  content: string;
}

export interface PortInfo {
  name: string;
  description: string;
  /** The USB ids look like an ESP32-S3 board. */
  likely: boolean;
}

export interface DeviceInfo {
  firmware: string;
  proto: number;
  width: number;
  height: number;
  free: number;
}

interface GoApp {
  Validate(doc: string): Promise<Problem[] | null>;
  OpenLayout(): Promise<FileResult | null>;
  SaveLayout(path: string, content: string): Promise<string>;
  ListPorts(): Promise<PortInfo[] | null>;
  SendLayout(port: string, content: string): Promise<DeviceInfo>;
  SetDirty(dirty: boolean): Promise<void>;
}

function goApp(): GoApp | undefined {
  if (typeof window === 'undefined') return undefined;
  return (window as unknown as { go?: { main?: { App?: GoApp } } }).go?.main?.App;
}

export function inDesktopApp(): boolean {
  return goApp() !== undefined;
}

export async function validate(doc: string): Promise<Problem[]> {
  const app = goApp();
  if (!app) return [];
  return (await app.Validate(doc)) ?? [];
}

export async function openLayout(): Promise<FileResult | null> {
  const app = goApp();
  if (app) return app.OpenLayout();
  return pickFileInBrowser();
}

/** Saves to path, or asks for a path when it is empty. Returns the path used, or '' if cancelled. */
export async function saveLayout(path: string, content: string): Promise<string> {
  const app = goApp();
  if (app) return app.SaveLayout(path, content);
  downloadInBrowser(path || 'layout.json', content);
  return path || 'layout.json';
}

export async function listPorts(): Promise<PortInfo[]> {
  const app = goApp();
  if (!app) return [];
  return (await app.ListPorts()) ?? [];
}

export async function sendLayout(port: string, content: string): Promise<DeviceInfo> {
  const app = goApp();
  if (!app) throw new Error('Sending to the device works in the desktop app.');
  return app.SendLayout(port, content);
}

function pickFileInBrowser(): Promise<FileResult | null> {
  return new Promise((resolve) => {
    const input = document.createElement('input');
    input.type = 'file';
    input.accept = '.json,application/json';
    input.onchange = async () => {
      const file = input.files?.[0];
      resolve(file ? { path: file.name, content: await file.text() } : null);
    };
    input.oncancel = () => resolve(null);
    input.click();
  });
}

function downloadInBrowser(name: string, content: string): void {
  const url = URL.createObjectURL(new Blob([content], { type: 'application/json' }));
  const a = document.createElement('a');
  a.href = url;
  a.download = name.split(/[\\/]/).pop() ?? 'layout.json';
  a.click();
  URL.revokeObjectURL(url);
}

/** Lets the desktop app ask before closing the window with unsaved changes. */
export function setDirty(dirty: boolean): void {
  void goApp()?.SetDirty(dirty);
}
