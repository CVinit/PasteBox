import type {
  AdminQueues,
  AlertEvent,
  AuditLog,
  ManagedConfigView,
  ManualWorkItem,
  Order,
  RedemptionBatch,
  RuntimeConfig,
  RuntimePanel,
  SEOTrafficSummary,
  WebhookEvent,
} from "../../api";
import type { AdminData, AdminTab } from "../../types";

export type AdminClientSubset = {
  adminDashboard: () => Promise<Record<string, unknown>>;
  adminOrders: () => Promise<{ orders: Order[] }>;
  adminQueues: () => Promise<AdminQueues>;
  adminRuntimeConfig: () => Promise<RuntimeConfig>;
  adminManagedConfig: () => Promise<ManagedConfigView>;
  adminRuntimePanel: () => Promise<RuntimePanel>;
  adminManualWorkItems: () => Promise<{ items: ManualWorkItem[] }>;
  adminRedemptionBatches: () => Promise<{ batches: RedemptionBatch[] }>;
  adminAlerts: () => Promise<{ alerts: AlertEvent[] }>;
  adminWebhookEvents: () => Promise<{ webhookEvents: WebhookEvent[] }>;
  adminAuditLogs: () => Promise<{ auditLogs: AuditLog[] }>;
  adminSEOTraffic?: () => Promise<SEOTrafficSummary>;
};

export type AdminSlicePatch = {
  stats?: Record<string, unknown>;
  data?: Partial<AdminData>;
  auditLogs?: AuditLog[];
};

export async function fetchAdminTabSlice(
  apiClient: AdminClientSubset,
  tab: AdminTab,
  options?: {
    hasRuntimeConfig?: boolean;
    hasManagedConfig?: boolean;
    force?: boolean;
  },
): Promise<AdminSlicePatch> {
  const force = Boolean(options?.force);
  const needRuntime = force || !options?.hasRuntimeConfig;
  const needManaged = force || !options?.hasManagedConfig;

  switch (tab) {
    case "overview": {
      const [stats, runtimePanel, manualWorkItems] = await Promise.allSettled([
        apiClient.adminDashboard(),
        apiClient.adminRuntimePanel(),
        apiClient.adminManualWorkItems(),
      ]);
      return {
        ...(stats.status === "fulfilled" ? { stats: stats.value } : {}),
        data: {
          ...(runtimePanel.status === "fulfilled"
            ? { runtimePanel: runtimePanel.value }
            : {}),
          ...(manualWorkItems.status === "fulfilled"
            ? { manualWorkItems: manualWorkItems.value.items }
            : {}),
        },
      };
    }
    case "seo": {
      const [seoTraffic, managedConfig] = await Promise.allSettled([
        apiClient.adminSEOTraffic
          ? apiClient.adminSEOTraffic()
          : Promise.resolve(null),
        needManaged ? apiClient.adminManagedConfig() : Promise.resolve(null),
      ]);
      return {
        data: {
          ...(seoTraffic.status === "fulfilled" && seoTraffic.value
            ? { seoTraffic: seoTraffic.value }
            : {}),
          ...(needManaged &&
          managedConfig.status === "fulfilled" &&
          managedConfig.value
            ? { managedConfig: managedConfig.value }
            : {}),
        },
      };
    }
    case "users":
    case "files":
    case "shares":
      return {};
    case "orders": {
      const [ordersResult] = await Promise.allSettled([
        apiClient.adminOrders(),
      ]);
      return {
        data:
          ordersResult.status === "fulfilled"
            ? { orders: ordersResult.value.orders }
            : {},
      };
    }
    case "audit": {
      const [logs] = await Promise.allSettled([apiClient.adminAuditLogs()]);
      return logs.status === "fulfilled"
        ? { auditLogs: logs.value.auditLogs }
        : {};
    }
    case "plans": {
      const [runtimeConfig, redemptionBatches] = await Promise.allSettled([
        needRuntime ? apiClient.adminRuntimeConfig() : Promise.resolve(null),
        apiClient.adminRedemptionBatches(),
      ]);
      return {
        data: {
          ...(needRuntime &&
          runtimeConfig.status === "fulfilled" &&
          runtimeConfig.value
            ? { runtimeConfig: runtimeConfig.value }
            : {}),
          ...(redemptionBatches.status === "fulfilled"
            ? { redemptionBatches: redemptionBatches.value.batches }
            : {}),
        },
      };
    }
    case "guest": {
      if (!needRuntime) return {};
      const [runtimeConfig] = await Promise.allSettled([
        apiClient.adminRuntimeConfig(),
      ]);
      return {
        data:
          runtimeConfig.status === "fulfilled"
            ? { runtimeConfig: runtimeConfig.value }
            : {},
      };
    }
    case "security": {
      const [runtimeConfig, managedConfig] = await Promise.allSettled([
        needRuntime ? apiClient.adminRuntimeConfig() : Promise.resolve(null),
        needManaged ? apiClient.adminManagedConfig() : Promise.resolve(null),
      ]);
      return {
        data: {
          ...(needRuntime &&
          runtimeConfig.status === "fulfilled" &&
          runtimeConfig.value
            ? { runtimeConfig: runtimeConfig.value }
            : {}),
          ...(needManaged &&
          managedConfig.status === "fulfilled" &&
          managedConfig.value
            ? { managedConfig: managedConfig.value }
            : {}),
        },
      };
    }
    case "configuration": {
      if (!needManaged) return {};
      const [managedConfig] = await Promise.allSettled([
        apiClient.adminManagedConfig(),
      ]);
      return {
        data:
          managedConfig.status === "fulfilled"
            ? { managedConfig: managedConfig.value }
            : {},
      };
    }
    case "services": {
      const [runtimeConfig, runtimePanel, alerts] = await Promise.allSettled([
        needRuntime ? apiClient.adminRuntimeConfig() : Promise.resolve(null),
        apiClient.adminRuntimePanel(),
        apiClient.adminAlerts(),
      ]);
      return {
        data: {
          ...(needRuntime &&
          runtimeConfig.status === "fulfilled" &&
          runtimeConfig.value
            ? { runtimeConfig: runtimeConfig.value }
            : {}),
          ...(runtimePanel.status === "fulfilled"
            ? { runtimePanel: runtimePanel.value }
            : {}),
          ...(alerts.status === "fulfilled"
            ? { alerts: alerts.value.alerts }
            : {}),
        },
      };
    }
    case "queues": {
      const [queues, webhooks] = await Promise.allSettled([
        apiClient.adminQueues(),
        apiClient.adminWebhookEvents(),
      ]);
      return {
        data: {
          ...(queues.status === "fulfilled" ? { queues: queues.value } : {}),
          ...(webhooks.status === "fulfilled"
            ? { webhookEvents: webhooks.value.webhookEvents }
            : {}),
        },
      };
    }
  }
}
