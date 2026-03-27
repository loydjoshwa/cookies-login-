// cookies

package main

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)
var users =map[string]string{
	"shabin":"1234",
}
func home(c *gin.Context){
	c.String(200,"welcome sign in to dashboard")
}
func Auth()gin.HandlerFunc{
	return func(c *gin.Context){
		user,err:=c.Cookie("session")
		if err!=nil||user==""{
			c.JSON(http.StatusUnauthorized,gin.H{"error":"no authorized"})
			c.Abort()
			return 
		}
		c.Set("user",user)
		c.Next()
	}

}
func logger(c *gin.Context){
	var Login struct{
		UserName string `json:"username" binding:"required,min=3"`
		Password string `json:"password" binding:"required,min=4"`
	}
	if err:=c.ShouldBindJSON(&Login);err!=nil{
		c.JSON(http.StatusBadRequest,gin.H{"error":"invalid data"})
		return
	}
	if pass,ok:=users[Login.UserName];ok&&pass==Login.Password{
		c.SetCookie("session",Login.UserName,3600,"/","localhost",false,true)
		c.JSON(http.StatusOK,gin.H{"message":"logged in"})
		return
	}
	c.JSON(http.StatusUnauthorized,gin.H{"error":"not found"})
}
func logout(c *gin.Context){
	c.SetCookie("session","",-1,"/","localhost",false,true)
	c.JSON(http.StatusOK,gin.H{"messgae":"logged out"})
}
func dashboard(c *gin.Context){
	user,_:=c.Get("session")
	c.JSON(http.StatusOK,gin.H{
		"message":"welcome",
		"user":user,
	})
}
func main() {
	fmt.Println()
	r:=gin.Default()
	public:=r.Group("/")
	public.GET("/",home)
	public.POST("/login",logger)
	public.GET("/logout",logout)
	protect:=r.Group("/dashboard")
	protect.Use(Auth())
	protect.GET("/",dashboard)
	r.Run(":2007")

}