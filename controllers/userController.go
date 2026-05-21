package controllers

import (
	"context"
	"gin-go-user-curd/config"
	"gin-go-user-curd/model"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// var userCollection = config.DB.Collection("users")

func getCollection() *mongo.Collection {
	return config.DB.Collection("users")
}

func CreateUser(c *gin.Context) {
	var user model.User

	if err := c.BindJSON(&user); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	result, err := getCollection().InsertOne(ctx, user)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(201, gin.H{"message": "User created successfully", "user": result})
}

func GetUsers(c *gin.Context) {

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer cancel()

	cursor, err := getCollection().Find(ctx, bson.M{})

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer cursor.Close(ctx)

	var users []model.User

	cursor.All(ctx, &users)

	c.JSON(200, users)

}

func GetUserbyId(c *gin.Context) {
	id := c.Param("id")

	objectid, _ := primitive.ObjectIDFromHex(id)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	var user model.User

	err := getCollection().FindOne(
		ctx,
		bson.M{
			"_id": objectid,
		}).Decode(&user)

	if err != nil {
		c.JSON(404, gin.H{"error": "User not found"})
		return
	}

	c.JSON(200, user)

}

func DeleteUser(c *gin.Context) {
	id := c.Param("id")

	objectid, _ := primitive.ObjectIDFromHex(id)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	_, err := getCollection().DeleteOne(
		ctx,
		bson.M{
			"_id": objectid,
		})

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message": "User deleted",
	})

}

func UpdateUser(c *gin.Context) {
	id := c.Param("id")

	objectid, _ := primitive.ObjectIDFromHex(id)

	var user model.User

	c.BindJSON(&user)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	defer cancel()

	update := bson.M{
		"$set": bson.M{
			"name":  user.Name,
			"email": user.Email,
		},
	}

	_, err := getCollection().UpdateOne(
		ctx,
		bson.M{
			"_id": objectid,
		},
		update,
	)

	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{
		"message": "User updated",
	})

}
