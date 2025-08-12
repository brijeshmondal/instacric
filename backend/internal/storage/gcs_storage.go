package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"strings"
	"time"

	"cloud.google.com/go/storage"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

// CacheItem represents a cached data item with metadata
type CacheItem struct {
	Data      interface{} `json:"data"`
	CachedAt  time.Time   `json:"cached_at"`
	ExpiresAt time.Time   `json:"expires_at"`
	Version   string      `json:"version"`
}

// CacheConfig defines cache settings for different data types
type CacheConfig struct {
	// Player stats: Updated weekly (7 days)
	PlayerStatsExpiry time.Duration
	// Team rankings: Updated monthly (30 days)
	RankingsExpiry time.Duration
	// Tournament/Series schedule: Updated when new tournaments are added (14 days)
	ScheduleExpiry time.Duration
	// Team info: Rarely changes (90 days)
	TeamInfoExpiry time.Duration
	// Player profiles: Updated seasonally (60 days)
	PlayerProfilesExpiry time.Duration
	// Static tournament data: Very stable (180 days)
	TournamentDataExpiry time.Duration
}

// DefaultCacheConfig returns sensible default expiry times
func DefaultCacheConfig() *CacheConfig {
	return &CacheConfig{
		PlayerStatsExpiry:    7 * 24 * time.Hour,   // 7 days
		RankingsExpiry:       30 * 24 * time.Hour,  // 30 days
		ScheduleExpiry:       14 * 24 * time.Hour,  // 14 days
		TeamInfoExpiry:       90 * 24 * time.Hour,  // 90 days
		PlayerProfilesExpiry: 60 * 24 * time.Hour,  // 60 days
		TournamentDataExpiry: 180 * 24 * time.Hour, // 180 days
	}
}

// GCSStorage handles Google Cloud Storage operations for caching
type GCSStorage struct {
	client     *storage.Client
	bucketName string
	config     *CacheConfig
	ctx        context.Context
}

// NewGCSStorage creates a new GCS storage client
func NewGCSStorage(bucketName string, credentialsPath string) (*GCSStorage, error) {
	ctx := context.Background()
	
	var client *storage.Client
	var err error
	
	if credentialsPath != "" {
		// Use service account key file
		client, err = storage.NewClient(ctx, option.WithCredentialsFile(credentialsPath))
	} else {
		// Use default credentials (ADC - Application Default Credentials)
		client, err = storage.NewClient(ctx)
	}
	
	if err != nil {
		return nil, fmt.Errorf("failed to create GCS client: %v", err)
	}

	gcs := &GCSStorage{
		client:     client,
		bucketName: bucketName,
		config:     DefaultCacheConfig(),
		ctx:        ctx,
	}

	// Verify bucket exists
	if err := gcs.verifyBucket(); err != nil {
		return nil, fmt.Errorf("bucket verification failed: %v", err)
	}

	log.Printf("GCS Storage initialized with bucket: %s", bucketName)
	return gcs, nil
}

// verifyBucket checks if the bucket exists and is accessible
func (gcs *GCSStorage) verifyBucket() error {
	bucket := gcs.client.Bucket(gcs.bucketName)
	_, err := bucket.Attrs(gcs.ctx)
	if err != nil {
		return fmt.Errorf("unable to access bucket %s: %v", gcs.bucketName, err)
	}
	return nil
}

// GetCacheKey generates a standardized cache key
func (gcs *GCSStorage) GetCacheKey(dataType, identifier string) string {
	// Use forward slashes for GCS object names (like directory structure)
	return fmt.Sprintf("cricket-cache/%s/%s.json", dataType, identifier)
}

// StoreData stores data in GCS with appropriate expiry
func (gcs *GCSStorage) StoreData(dataType, identifier string, data interface{}) error {
	expiry := gcs.getExpiryForDataType(dataType)
	
	cacheItem := CacheItem{
		Data:      data,
		CachedAt:  time.Now().UTC(),
		ExpiresAt: time.Now().UTC().Add(expiry),
		Version:   "1.0",
	}

	jsonData, err := json.Marshal(cacheItem)
	if err != nil {
		return fmt.Errorf("failed to marshal cache item: %v", err)
	}

	key := gcs.GetCacheKey(dataType, identifier)
	
	bucket := gcs.client.Bucket(gcs.bucketName)
	obj := bucket.Object(key)
	
	writer := obj.NewWriter(gcs.ctx)
	writer.ContentType = "application/json"
	
	// Set metadata
	writer.Metadata = map[string]string{
		"data-type":   dataType,
		"identifier":  identifier,
		"cached-at":   cacheItem.CachedAt.Format(time.RFC3339),
		"expires-at":  cacheItem.ExpiresAt.Format(time.RFC3339),
		"version":     cacheItem.Version,
	}

	if _, err := writer.Write(jsonData); err != nil {
		writer.Close()
		return fmt.Errorf("failed to write to GCS: %v", err)
	}

	if err := writer.Close(); err != nil {
		return fmt.Errorf("failed to close GCS writer: %v", err)
	}

	log.Printf("Stored %s/%s in GCS (expires: %v)", dataType, identifier, cacheItem.ExpiresAt.Format(time.RFC3339))
	return nil
}

// GetData retrieves data from GCS if not expired
func (gcs *GCSStorage) GetData(dataType, identifier string) (interface{}, bool, error) {
	key := gcs.GetCacheKey(dataType, identifier)
	
	bucket := gcs.client.Bucket(gcs.bucketName)
	obj := bucket.Object(key)
	
	reader, err := obj.NewReader(gcs.ctx)
	if err != nil {
		if err == storage.ErrObjectNotExist {
			return nil, false, nil // Cache miss
		}
		return nil, false, fmt.Errorf("failed to read from GCS: %v", err)
	}
	defer reader.Close()

	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, false, fmt.Errorf("failed to read object data: %v", err)
	}

	var cacheItem CacheItem
	if err := json.Unmarshal(data, &cacheItem); err != nil {
		return nil, false, fmt.Errorf("failed to unmarshal cache item: %v", err)
	}

	// Check if expired
	if time.Now().UTC().After(cacheItem.ExpiresAt) {
		log.Printf("Cache expired for %s/%s (expired: %v)", dataType, identifier, cacheItem.ExpiresAt.Format(time.RFC3339))
		// Optionally delete expired item
		go gcs.deleteObject(key)
		return nil, false, nil // Cache miss due to expiry
	}

	log.Printf("Cache hit for %s/%s (expires: %v)", dataType, identifier, cacheItem.ExpiresAt.Format(time.RFC3339))
	return cacheItem.Data, true, nil
}

// DeleteData removes data from cache
func (gcs *GCSStorage) DeleteData(dataType, identifier string) error {
	key := gcs.GetCacheKey(dataType, identifier)
	return gcs.deleteObject(key)
}

// deleteObject removes an object from GCS
func (gcs *GCSStorage) deleteObject(key string) error {
	bucket := gcs.client.Bucket(gcs.bucketName)
	obj := bucket.Object(key)
	
	if err := obj.Delete(gcs.ctx); err != nil {
		if err == storage.ErrObjectNotExist {
			return nil // Already deleted
		}
		return fmt.Errorf("failed to delete object %s: %v", key, err)
	}
	
	log.Printf("Deleted cached object: %s", key)
	return nil
}

// getExpiryForDataType returns appropriate expiry duration based on data type
func (gcs *GCSStorage) getExpiryForDataType(dataType string) time.Duration {
	switch strings.ToLower(dataType) {
	case "player-stats", "player_stats", "playerstats":
		return gcs.config.PlayerStatsExpiry
	case "rankings", "team-rankings", "team_rankings":
		return gcs.config.RankingsExpiry
	case "schedule", "tournament-schedule", "series-schedule":
		return gcs.config.ScheduleExpiry
	case "team-info", "team_info", "teams":
		return gcs.config.TeamInfoExpiry
	case "player-profiles", "player_profiles", "players":
		return gcs.config.PlayerProfilesExpiry
	case "tournament-data", "tournament_data", "tournaments":
		return gcs.config.TournamentDataExpiry
	default:
		// Default expiry for unknown types (7 days)
		return 7 * 24 * time.Hour
	}
}

// ListCachedItems returns a list of all cached items with their metadata
func (gcs *GCSStorage) ListCachedItems(prefix string) ([]string, error) {
	bucket := gcs.client.Bucket(gcs.bucketName)
	
	query := &storage.Query{
		Prefix: fmt.Sprintf("cricket-cache/%s", prefix),
	}
	
	var items []string
	it := bucket.Objects(gcs.ctx, query)
	
	for {
		attrs, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to iterate objects: %v", err)
		}
		items = append(items, attrs.Name)
	}
	
	return items, nil
}

// ClearExpiredCache removes all expired cache items
func (gcs *GCSStorage) ClearExpiredCache() error {
	bucket := gcs.client.Bucket(gcs.bucketName)
	
	query := &storage.Query{
		Prefix: "cricket-cache/",
	}
	
	it := bucket.Objects(gcs.ctx, query)
	
	for {
		attrs, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return fmt.Errorf("failed to iterate objects: %v", err)
		}
		
		// Check if expired based on metadata
		if expiresAtStr, exists := attrs.Metadata["expires-at"]; exists {
			if expiresAt, err := time.Parse(time.RFC3339, expiresAtStr); err == nil {
				if time.Now().UTC().After(expiresAt) {
					if err := gcs.deleteObject(attrs.Name); err != nil {
						log.Printf("Failed to delete expired cache item %s: %v", attrs.Name, err)
					}
				}
			}
		}
	}
	
	return nil
}

// GetCacheStats returns statistics about cached items
func (gcs *GCSStorage) GetCacheStats() (map[string]interface{}, error) {
	bucket := gcs.client.Bucket(gcs.bucketName)
	
	query := &storage.Query{
		Prefix: "cricket-cache/",
	}
	
	stats := map[string]interface{}{
		"total_items":    0,
		"expired_items":  0,
		"data_types":     make(map[string]int),
		"total_size":     int64(0),
		"oldest_item":    time.Now().UTC(),
		"newest_item":    time.Time{},
	}
	
	it := bucket.Objects(gcs.ctx, query)
	
	for {
		attrs, err := it.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("failed to iterate objects: %v", err)
		}
		
		stats["total_items"] = stats["total_items"].(int) + 1
		stats["total_size"] = stats["total_size"].(int64) + attrs.Size
		
		// Track data types
		if dataType, exists := attrs.Metadata["data-type"]; exists {
			dataTypes := stats["data_types"].(map[string]int)
			dataTypes[dataType]++
		}
		
		// Check expiry
		if expiresAtStr, exists := attrs.Metadata["expires-at"]; exists {
			if expiresAt, err := time.Parse(time.RFC3339, expiresAtStr); err == nil {
				if time.Now().UTC().After(expiresAt) {
					stats["expired_items"] = stats["expired_items"].(int) + 1
				}
			}
		}
		
		// Track oldest and newest items
		if attrs.Created.Before(stats["oldest_item"].(time.Time)) {
			stats["oldest_item"] = attrs.Created
		}
		if attrs.Created.After(stats["newest_item"].(time.Time)) {
			stats["newest_item"] = attrs.Created
		}
	}
	
	return stats, nil
}

// Close closes the GCS client
func (gcs *GCSStorage) Close() error {
	return gcs.client.Close()
}
