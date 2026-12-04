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

    <div v-if="privacyLoaded" class="privacy-section">
      <h3 class="privacy-section-title">{{ privacySectionTitle }}</h3>
      <div class="settings-items">
        <div
          class="item toggle-container privacy-mode-row"
          @mouseenter="showConfigLockedTooltip"
          @mouseleave="hideConfigLockedTooltip"
        >
          <div class="toggle-name-container">
            <span class="toggle-name">{{ previewCacheModeLabel }}</span>
            <HelpTooltipIcon :text="previewCacheModeDescription" />
          </div>
          <span class="privacy-mode-value">{{ previewCacheModeDisplay }}</span>
        </div>

        <ToggleSwitch
          v-for="item in privacyToggles"
          :key="item.key"
          class="item"
          :model-value="item.value"
          :name="item.name"
          :description="item.description"
          :disabled="true"
          :value-tooltip="configLockedMessage"
        />
      </div>
    </div>
  </div>
</template>

<script>
import { notify } from "@/notify";
import { state, mutations } from "@/store";
import { get as getSettings, getAnalytics, updateAnalytics } from "@/api/settings";
import HelpTooltipIcon from "@/components/HelpTooltipIcon.vue";
import ToggleSwitch from "@/components/settings/ToggleSwitch.vue";
import SettingsButton from "@/components/settings/SettingsButton.vue";
import {
  hideInteractiveTooltip,
  showHoverTooltip,
} from "@/utils/tooltipHelp.js";

export default {
  name: "systemAdmin",
  components: {
    HelpTooltipIcon,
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
      privacySectionTitle: "Privacy",
      previewCacheModeLabel: "Preview cache mode",
      previewCacheModeDescription:
        "Configured via server.privacy.previewCacheMode in config.yaml (disk, memory, or none).",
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
    configLockedMessage() {
      return this.$t("settings.userDefaultFieldLockedFromConfig");
    },
    previewCacheModeDisplay() {
      const mode = (this.privacy.previewCacheMode || "disk").toLowerCase();
      if (mode === "memory") {
        const maxMB = this.privacy.memoryCacheMaxSizeMB > 0 ? this.privacy.memoryCacheMaxSizeMB : 64;
        const ttlSec = this.privacy.memoryCacheTTLSeconds > 0 ? this.privacy.memoryCacheTTLSeconds : 300;
        return `Memory (${maxMB} MiB, ${ttlSec}s TTL)`;
      }
      if (mode === "none") {
        return "None";
      }
      return "Disk";
    },
    privacyToggles() {
      return [
        {
          key: "noStoreResponses",
          name: "No-store HTTP responses",
          description:
            "Send Cache-Control: private, no-store on content, preview, stream, and API responses (server.privacy.noStoreResponses).",
          value: this.privacy.noStoreResponses,
        },
        {
          key: "redactLogPaths",
          name: "Redact paths in logs",
          description:
            "Omit filenames, paths, and URL query strings from operational error and panic logs (server.privacy.redactLogPaths).",
          value: this.privacy.redactLogPaths,
        },
        {
          key: "purgeActivityWhenDisabled",
          name: "Purge activity when disabled",
          description:
            "Continue running activity retention purges even when database.activity.disabled is true (server.privacy.purgeActivityWhenDisabled).",
          value: this.privacy.purgeActivityWhenDisabled,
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
    showConfigLockedTooltip(event) {
      showHoverTooltip(this.configLockedMessage, event);
    },
    hideConfigLockedTooltip() {
      hideInteractiveTooltip();
    },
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

.privacy-section {
  margin-top: 1.5em;
  padding-top: 1em;
  border-top: 1px solid var(--divider);
}

.privacy-section-title {
  margin: 0 0 0.25em;
  padding: 0 1em;
  font-size: 1rem;
  font-weight: 600;
  color: var(--textPrimary);
}

.privacy-mode-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 1rem;
  opacity: 0.5;
  cursor: not-allowed;
}

.toggle-name-container {
  display: flex;
  align-items: center;
}

.privacy-mode-value {
  color: var(--textSecondary);
  font-size: 0.95rem;
}
</style>
