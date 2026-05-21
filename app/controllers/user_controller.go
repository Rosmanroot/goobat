package controllers

import (
	"net/http"

	"github.com/gieart87/gotoko/app/consts"
	"github.com/gieart87/gotoko/app/core/session/auth"
	"github.com/gieart87/gotoko/app/models"
	"github.com/google/uuid"
	"github.com/unrolled/render"
)


func (server *Server) Login(w http.ResponseWriter, r *http.Request) {
	render := render.New(render.Options{Layout: "layout", Extensions: []string{".html"}})
	_ = render.HTML(w, http.StatusOK, "login", map[string]interface{}{
		"Error": r.URL.Query().Get("error"),
	})
}

func (server *Server) DoLogin(w http.ResponseWriter, r *http.Request) {
	email := r.FormValue("email")
	password := r.FormValue("password")

	userModel := models.User{}

	user, err := userModel.FindByEmail(server.DB, email)
	
	if err != nil || user == nil || !auth.ComparePassword(password, user.Password) {
		http.Redirect(w, r, "/login?error=Email atau password salah", http.StatusSeeOther)
		return
	}


	session, _ := auth.GetSessionUser(r)
	session.Values["user_id"] = user.ID
	_ = session.Save(r, w)

if user.RoleID != nil && user.Role.Name != "" {
    if user.Role.Name == consts.RoleAdmin || user.Role.Name == consts.RoleOperator {
        http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther)
        return
    }
}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (server *Server) Register(w http.ResponseWriter, r *http.Request) {
	render := render.New(render.Options{Layout: "layout", Extensions: []string{".html"}})
	_ = render.HTML(w, http.StatusOK, "register", map[string]interface{}{
		"Error": r.URL.Query().Get("error"),
	})
}

func (server *Server) DoRegister(w http.ResponseWriter, r *http.Request) {
	firstName := r.FormValue("first_name")
	lastName := r.FormValue("last_name")
	email := r.FormValue("email")
	password := r.FormValue("password")

	if firstName == "" || email == "" || password == "" {
		http.Redirect(w, r, "/register?error=Data tidak lengkap", http.StatusSeeOther)
		return
	}

	userModel := models.User{}
	hashedPassword, _ := auth.MakePassword(password)

	params := &models.User{
		ID:        uuid.New().String(),
		FirstName: firstName,
		LastName:  lastName,
		Email:     email,
		Password:  hashedPassword,
	}

	user, err := userModel.CreateUser(server.DB, params)
	if err != nil {
		http.Redirect(w, r, "/register?error=Gagal mendaftar, cek database", http.StatusSeeOther)
		return
	}

	session, _ := auth.GetSessionUser(r)
	session.Values["user_id"] = user.ID
	_ = session.Save(r, w)

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (server *Server) Logout(w http.ResponseWriter, r *http.Request) {
	session, _ := auth.GetSessionUser(r)
	delete(session.Values, "user_id")
	session.Options.MaxAge = -1
	_ = session.Save(r, w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}