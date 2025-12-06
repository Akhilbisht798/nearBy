package redis

import (
	"context"
	"fmt"
	"log"

	"github.com/redis/go-redis/v9"
)

var (
	Client *redis.Client
	Ctx    = context.Background()
)

func InitRedis(addr string) error {
	Client = redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: "",
		DB:       0,
	})

	_, err := Client.Ping(Ctx).Result()

	if err != nil {
		return fmt.Errorf("failed to connect to redis: ", err)
	}

	log.Println("Redis connected successfully")
	return nil
}

// AddUserLocation adds or updates a user's location
func AddUserLocation(userID string, latitude, longitude float64) error {
	// GEOADD key longitude latitude member
	// Note: Redis uses (longitude, latitude) order!
	err := Client.GeoAdd(Ctx, "users:locations", &redis.GeoLocation{
		Name:      userID,
		Longitude: longitude,
		Latitude:  latitude,
	}).Err()

	if err != nil {
		return fmt.Errorf("failed to add user location: %w", err)
	}

	return nil
}

// GetUsersNearby finds users within a radius (in meters) of given coordinates
func GetUsersNearby(latitude, longitude float64, radius float64) ([]redis.GeoLocation, error) {
	// GEORADIUS key longitude latitude radius unit [WITHCOORD] [WITHDIST] [COUNT count]
	// radius is in meters, can use "km", "mi", "ft" for other units
	locations, err := Client.GeoRadius(Ctx, "users:locations", longitude, latitude, &redis.GeoRadiusQuery{
		Radius:    radius, // in meters
		Unit:      "m",    // meters
		WithCoord: true,   // include coordinates in response
		WithDist:  true,   // include distance in response
		// Count:    10,   // limit results (optional)
		// Sort:     "ASC", // sort by distance (optional)
	}).Result()

	if err != nil {
		return nil, fmt.Errorf("failed to get nearby users: %w", err)
	}

	return locations, nil
}

func GetUserLocation(userID string) (*redis.GeoPos, error) {
	positions, err := Client.GeoPos(Ctx, "users:locations", userID).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get user location: %w", err)
	}

	if len(positions) == 0 || positions[0] == nil {
		return nil, fmt.Errorf("user location not found")
	}

	return positions[0], nil
}

// RemoveUser removes a user's location
func RemoveUser(userID string) error {
	err := Client.ZRem(Ctx, "users:locations", userID).Err()
	if err != nil {
		return fmt.Errorf("failed to remove user: %w", err)
	}
	return nil
}

// GetDistance calculates distance between two users (in meters)
func GetDistance(userID1, userID2 string) (float64, error) {
	distance, err := Client.GeoDist(Ctx, "users:locations", userID1, userID2, "m").Result()
	if err != nil {
		return 0, fmt.Errorf("failed to calculate distance: %w", err)
	}
	return distance, nil
}
