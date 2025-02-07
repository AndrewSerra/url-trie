/*
 * Created on Fri Jan 17 2025
 *
 * Copyright © 2025 Andrew Serra <andy@serra.us>
 */
package main

import (
	urltrie "github.com/AndrewSerra/sample-trie/url-trie"
)

func main() {
	var APIEndpoints = []string{
		"/",
		"/api/v2/users/profile/settings/notifications/preferences/email",
		"/api/v1/products",
		"/api/v1/products",
		"/api/v1/stores",
		"/api/v3/analytics/dashboard/realtime/visitors/count",
		"/api/v3/analytics/dashboard/realtime",
		"/api/v1/auth/login",
		"/api/v1/auth/logout",
		"/api/v1/auth",
		"/api/v2/orders/tracking/shipment/status",
		"/api/v1/payments/transactions/history",
		"/api/v2/inventory/items/search",
		"/api/v3/metrics/system/health",
		"/api/v1/customers/feedback/ratings",
		"/api/v2/support/tickets/priority/high",
		"/api/v1/catalog/categories/tree",
		"/api/v2/media/upload/batch",
		"/api/v3/reports/sales/monthly",
		"/api/v1/subscriptions/plans",
		"/api/v2/notifications/push",
		"/api/v1/cart/items/bulk",
		"/api/v2/shipping/rates/calculate",
		"/api/v3/audit/logs/export",
		"/api/v1/wishlist/shared",
		"/api/v2/recommendations/personalized",
		"/api/v1/comments/moderation/queue",
		"/api/v2/search/advanced/filters",
		"/api/v3/integrations/webhook/configure",
		"/api/v1/locations/nearest",
		"/api/v2/maintenance/schedule",
		"/api/v1/documents/conversion",
		"/api/v2/events/calendar/sync",
		"/api/v3/backup/automated/settings",
		"/api/v1/tags/suggestions",
		"/api/v2/cache/invalidate",
		"/api/v1/reviews/flagged",
		"/api/v2/permissions/roles/assign",
		"/api/v3/monitoring/alerts/configuration",
		"/api/v1/newsletter/subscribers/segment",
		"/api/v2/authentication/mfa/setup",
		"/api/v1/invoices/generate/pdf",
		"/api/v2/marketing/campaigns/statistics",
		"/api/v3/logs/error/aggregation",
		"/api/v1/preferences/theme",
		"/api/v2/workflow/approval/steps",
	}

	// var APIEndpointsParams = []string{
	// 	"/api/v1/users/{userId}/profile",
	// 	"/api/v2/products/{productId}/variants/{variantId}",
	// 	"/api/v1/orders/{orderId}/items/{itemId}/tracking",
	// 	"/api/v3/organizations/{orgId}/teams/{teamId}/members/{memberId}",
	// 	"/api/v2/posts/{postId}/comments/{commentId}/replies",
	// 	"/api/v1/stores/{storeId}/inventory/{skuId}/availability",
	// 	"/api/v2/events/{eventId}/tickets/{ticketId}/transfer/{recipientId}",
	// 	"/api/v3/projects/{projectId}/environments/{envId}/deployments/{deployId}/logs",
	// 	"/api/v1/chats/{chatId}/messages/{messageId}",
	// 	"/api/v2/accounts/{accountId}/subscriptions/{subId}/usage/{year}/{month}",
	// 	"/api/v3/workspaces/{workspaceId}/documents/{docId}/versions/{versionId}/diff",
	// 	"/api/v1/games/{gameId}/levels/{levelId}/scores/{userId}",
	// 	"/api/v2/playlists/{playlistId}/tracks/{trackId}/position/{position}",
	// 	"/api/v3/datasets/{datasetId}/models/{modelId}/predictions/{batchId}",
	// 	"/api/v1/regions/{regionId}/zones/{zoneId}/clusters/{clusterId}/nodes/{nodeId}",
	// }

	trie := urltrie.NewUrlTrie(APIEndpoints...)

	trie.Root().DFS(0)
}
