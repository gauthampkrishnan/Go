package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
	"webApp/config"
	"webApp/render"

	"github.com/alexedwards/scs/v2"
)

const portNumber = ":8080"

var session *scs.SessionManager
var app config.AppConfig

func main() {

	app.InProduction = false

	session = scs.New()
	session.Lifetime = 24 * time.Hour
	session.Cookie.Persist = true
	session.Cookie.SameSite = http.SameSiteLaxMode
	session.Cookie.Secure = app.InProduction
	app.Session = session

	tc, err := render.CreateTemplateCache()
	if err != nil {
		log.Fatal(err)
	}
	app.TemplateCache = tc
	app.UseCache = true
	repo := NewRepo(&app)

	NewHandlers(repo)

	render.NewTemplate(&app)

	fmt.Println(fmt.Sprintf("Starting app on port %s", portNumber))

	srv := &http.Server{
		Addr:    portNumber,
		Handler: routes(&app),
	}

	err = srv.ListenAndServe()
	log.Fatal(err)
	// _ = http.ListenAndServe(portNumber, nil)

}
