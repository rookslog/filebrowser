<template>
  <div class="card-content">
    <div class="settings-items">
      <ToggleSwitch class="item" v-model="localuser.disableUpdateNotifications" @change="updateSettings"
        :name="$t('profileSettings.disableUpdateNotifications')"
        :description="$t('profileSettings.disableUpdateNotificationsDescription')" />
      <ToggleSwitch class="item" v-model="analyticsEnabled" :disabled="analyticsLoading || !publishSupported"
        @update:modelValue="updateAnalytics" :name="$t('settings.analyticsEnabled')"
        :description="$t('settings.analyticsEnabledDescription')" />
      <SettingsButton class="item" :name="$t('settings.analyticsView')"
        :description="$t('settings.analyticsViewDescription')" @click="openAnalyticsPrompt" />
      <SettingsButton class="item" :name="$t('settings.configViewerOpen')"
        :description="$t('settings.configViewerDescription')" @click="openConfigViewerPrompt" />
    </div>

    <div class="privacy-status-card" v-if="privacyLoaded">
      <div class="privacy-status-header">
        <h3><code>{{ privacySectionKey }}</code></h3>
        <span class="privacy-readonly-badge">{{ $t("general.readOnly", { suffix: "" }) }}</span>
      </div>
      <div class="privacy-status-grid">
        <div class="privacy-status-row" v-for="row in privacyRows" :key="row.key">
          <span class="privacy-label"><code>{{ row.key }}</code></span>
          <span class="privacy-value" :class="{ active: row.active }">{{ row.value }}</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { notify } from "@/notify";
import { state, mutations } from "@/store";
import { get as getSettings, getAnalytics, updateAnalytics } from "@/api/settings";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";
import SettingsButton from "@/components/settings/SettingsButton.vue";

export default {
  name: "systemAdmin",
  components: {
    ToggleSwitch,
    SettingsButton,
  },
  data() {
    return {
      localuser: { disableUpdateNotifications: false },
      analyticsEnabled: false,
      publishSupported: false,
      analyticsLoading: false,
      privacyLoaded: false,
      privacySectionKey: "server.privacy",
      privacy: {
        previewCacheMode: "",
        memoryCacheMaxSizeMB: 0,
        memoryCacheTTLSeconds: 0,
        noStoreResponses: false,
        redactLogPaths: false,
        purgeActivityWhenDisabled: false,
      },
    };
  },
  computed: {
    previewCacheModeDisplay() {
      const mode = (this.privacy.previewCacheMode || "disk").toLowerCase();
      if (mode === "memory") {
        const maxMB = this.privacy.memoryCacheMaxSizeMB > 0 ? this.privacy.memoryCacheMaxSizeMB : 64;
        const ttlSec = this.privacy.memoryCacheTTLSeconds > 0 ? this.privacy.memoryCacheTTLSeconds : 300;
        return `memory (${maxMB} MiB, ${ttlSec}s TTL)`;
      }
      return mode;
    },
    privacyRows() {
      const enabledLabel = this.$t("general.enabled", { suffix: "" });
      const disabledLabel = this.$t("general.disabled", { suffix: "" });
      const mode = (this.privacy.previewCacheMode || "disk").toLowerCase();
      return [
        {
          key: "previewCacheMode",
          value: this.previewCacheModeDisplay,
          active: mode === "memory" || mode === "none",
        },
        {
          key: "noStoreResponses",
          value: this.privacy.noStoreResponses ? enabledLabel : disabledLabel,
          active: this.privacy.noStoreResponses,
        },
        {
          key: "redactLogPaths",
          value: this.privacy.redactLogPaths ? enabledLabel : disabledLabel,
          active: this.privacy.redactLogPaths,
        },
        {
          key: "purgeActivityWhenDisabled",
          value: this.privacy.purgeActivityWhenDisabled ? enabledLabel : disabledLabel,
          active: this.privacy.purgeActivityWhenDisabled,
        },
      ];
    },
  },
  async mounted() {
    this.localuser = {
      disableUpdateNotifications: false,
      ...state.user,
    };
    await Promise.all([this.loadAnalytics(), this.loadPrivacyStatus()]);
  },
  methods: {
    async loadPrivacyStatus() {
      try {
        const serverSettings = await getSettings("server");
        if (serverSettings?.privacy) {
          this.privacy = {
            ...this.privacy,
            ...serverSettings.privacy,
          };
        }
        this.privacyLoaded = true;
      } catch (e) {
        console.error(e);
      }
    },
    async updateSettings(event) {
      if (event && typeof event.preventDefault === "function") {
        event.preventDefault();
      }
      try {
        void mutations.updateCurrentUser(this.localuser);
        notify.showSuccessToast(this.$t("settings.settingsUpdated"));
      } catch (e) {
        console.error(e);
      }
    },
    async loadAnalytics() {
      try {
        const status = await getAnalytics();
        this.analyticsEnabled = status.enabled;
        this.publishSupported = status.publishSupported;
      } catch (e) {
        console.error(e);
        notify.showErrorToast(e?.message || this.$t("settings.analyticsLoadFailed"));
      }
    },
    async updateAnalytics() {
      if (!this.publishSupported) {
        this.analyticsEnabled = false;
        return;
      }
      this.analyticsLoading = true;
      try {
        const status = await updateAnalytics({ enabled: this.analyticsEnabled });
        this.analyticsEnabled = status.enabled;
        notify.showSuccessToast(this.$t("settings.settingsUpdated"));
      } catch (e) {
        console.error(e);
        notify.showErrorToast(e?.message || this.$t("settings.analyticsUpdateFailed"));
        await this.loadAnalytics();
      } finally {
        this.analyticsLoading = false;
      }
    },
    openAnalyticsPrompt() {
      mutations.showPrompt({
        name: "analytics-diagnostic",
        props: {
          title: this.$t("settings.analyticsView"),
        },
      });
    },
    openConfigViewerPrompt() {
      mutations.showPrompt({
        name: "config-viewer",
        props: {
          title: this.$t("settings.configViewer"),
        },
      });
    },
  },
};
</script>

<style scoped>
.card-content {
  margin-top: 1em;
}

.privacy-status-card {
  margin-top: 1.5em;
  padding: 1em 1.25em;
  border-radius: 0.75em;
  background: var(--surfaceSecondary);
  border: 1px solid var(--divider);
}

.privacy-status-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75em;
  margin-bottom: 0.75em;
}

.privacy-status-header h3 {
  margin: 0;
  font-size: 1em;
}

.privacy-readonly-badge {
  font-size: 0.75em;
  padding: 0.2em 0.6em;
  border-radius: 999px;
  border: 1px solid var(--divider);
  color: var(--textSecondary);
}

.privacy-status-grid {
  display: flex;
  flex-direction: column;
  gap: 0.5em;
}

.privacy-status-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 1em;
  padding: 0.35em 0;
  border-top: 1px solid var(--divider);
}

.privacy-label {
  color: var(--textSecondary);
}

.privacy-value {
  font-weight: 600;
}

.privacy-value.active {
  color: var(--primaryColor);
}
</style>
