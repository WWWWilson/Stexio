package api

import "github.com/gin-gonic/gin"

func SetupRouter() *gin.Engine {
	r := gin.Default()

	api := r.Group("/api")
	{
		api.GET("/health", Health)

		api.GET("/pools", GetPools)
		api.GET("/pools/:pool", GetPool)

		api.GET("/users/:address/overview", GetUserOverview)
		api.GET("/users/:address/stakes", GetUserStakes)
		api.GET("/users/:address/rewards", GetUserRewards)

		api.GET("/events", GetEvents)
	}

	return r
}