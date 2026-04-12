package handlers

import (
	"net/http"
	"rplibrary/middleware"
	"rplibrary/repositories"
	"rplibrary/utils"

	"github.com/gin-gonic/gin"
)

func GetMe(c *gin.Context) {
	userID := middleware.GetUserID(c)

	user, err := repositories.FindUserByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": toUserResponse(user)})
}

func UploadAvatar(c *gin.Context) {
	userID := middleware.GetUserID(c)

	user, err := repositories.FindUserByID(userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	file, err := c.FormFile("avatar")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Avatar file is required"})
		return
	}

	if err := utils.ValidateFileSize(file, utils.MaxAvatarSize); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	detectedMIME, err := utils.ValidateImageContent(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	savePath, err := utils.SaveUploadedFile(file, "avatars", detectedMIME)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process image"})
		return
	}

	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save image"})
		return
	}

	user.Avatar = savePath

	if err := repositories.UpdateUser(user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update avatar"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": toUserResponse(user)})
}
