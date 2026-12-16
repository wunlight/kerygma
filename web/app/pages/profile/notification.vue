<template>
  <div class="flex flex-col p-3">
    <div class="card-surface flex flex-col p-3 rounded-md divide-y divide-slate-300">
      <div class="flex-1 py-1">
        <div class="flex items-center justify-between h-9">
          <div class="flex items-center gap-3">
            <span class="icon-[tabler--bell-ringing] text-xl"></span>
            <p>Notify on Apps</p>
          </div>
          <label for="notify_on_app" class="toggle-switch">
            <input type="checkbox" id="notify_on_app" class="sr-only" />
          </label>
        </div>
      </div>
      <div class="flex flex-col flex-1 py-1">
        <div class="flex items-center justify-between h-9">
          <div class="flex items-center gap-3">
            <span class="icon-[tabler--brand-telegram] text-xl"></span>
            <p>Notify on Telegram</p>
          </div>
          <label for="notify_on_telegram" class="toggle-switch">
            <input type="checkbox" id="notify_on_telegram" class="sr-only" />
          </label>
        </div>

        <div class="flex flex-col items-center gap-3 py-3">
          <div class="card-surface flex items-center justify-between p-3 w-full rounded-md">
            <div class="flex flex-col">
              <p class="text-sm text-slate-500">Connected Account</p>
              <p>Username</p>
            </div>
            <button class="btn danger outlined sm no-padding">
              <span class="icon-[tabler--plug-connected]"></span>
            </button>
          </div>

          <button class="btn sm">
            <span>Connect to Telegram</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
