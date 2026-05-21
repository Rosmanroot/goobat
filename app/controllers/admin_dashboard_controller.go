package controllers

import (
    "fmt"
    "time"
	"net/http"
    "strconv"
    "os"
    "io"
    "bytes"       
    "encoding/json"

    "path/filepath"
    "github.com/gosimple/slug"
    "github.com/google/uuid"
    "github.com/gorilla/mux"
    "github.com/shopspring/decimal"
    "github.com/gieart87/gotoko/app/models"
	"github.com/gieart87/gotoko/app/core/session/auth"
	"github.com/unrolled/render"
    "gorm.io/gorm"
)

type ProductAI struct {
    Name string `json:"name"`
    Desc string `json:"desc"`
}

func adminRender() *render.Render {
	return render.New(render.Options{
		Layout:     "admin_layout", 
		Extensions: []string{".html", ".tmpl"},
		Directory:  "templates", 
	})
}

func (server *Server) AdminDashboard(w http.ResponseWriter, r *http.Request) {
	user := auth.CurrentUser(server.DB, w, r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	
	_ = adminRender().HTML(w, http.StatusOK, "pages/admin_dashboard", map[string]interface{}{
		"user": user,
	})
}

func (server *Server) AdminProducts(w http.ResponseWriter, r *http.Request) {
    var products []models.Product
    
    err := server.DB.Debug().
        Preload("Categories").    
        Preload("ProductImages"). 
        Order("created_at desc"). 
        Find(&products).Error

    if err != nil {
        fmt.Println("Error query produk:", err)
    }

    _ = adminRender().HTML(w, http.StatusOK, "pages/admin_product", map[string]interface{}{
        "products": products,
    })
}

func (server *Server) AdminOrders(w http.ResponseWriter, r *http.Request) {
	user := auth.CurrentUser(server.DB, w, r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	_ = adminRender().HTML(w, http.StatusOK, "pages/show_order", map[string]interface{}{
		"user": user,
	})
}


func (server *Server) AdminCustomers(w http.ResponseWriter, r *http.Request) {
	user := auth.CurrentUser(server.DB, w, r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	_ = adminRender().HTML(w, http.StatusOK, "pages/admin_customers", map[string]interface{}{
		"user": user,
	})
}


func (server *Server) CreateProductPage(w http.ResponseWriter, r *http.Request) {
    user := auth.CurrentUser(server.DB, w, r)
    if user == nil {
        http.Redirect(w, r, "/login", http.StatusSeeOther)
        return
    }

    var categories []models.Category
    err := server.DB.Order("name asc").Find(&categories).Error
    if err != nil {
        fmt.Println("Gagal mengambil kategori:", err)
    }


    _ = adminRender().HTML(w, http.StatusOK, "pages/admin_product_create", map[string]interface{}{
        "user":       user,
        "categories": categories, 
    })
}

func (server *Server) StoreProduct(w http.ResponseWriter, r *http.Request) {
   
    user := auth.CurrentUser(server.DB, w, r)
    if user == nil {
        http.Redirect(w, r, "/login", http.StatusSeeOther)
        return
    }

   
    name := r.FormValue("name")
    priceStr := r.FormValue("price")
    stockStr := r.FormValue("stock")
    categoryID := r.FormValue("category_id")
    shortDesc := r.FormValue("short_description")


    price, _ := decimal.NewFromString(priceStr)
    stock, _ := strconv.Atoi(stockStr)
    productID := uuid.New().String() 

    
    var categories []models.Category
    if categoryID != "" {
        var category models.Category
        if err := server.DB.Where("id = ?", categoryID).First(&category).Error; err == nil {
            categories = append(categories, category)
        }
    }


    newProduct := models.Product{
        ID:         productID,
        UserID:     user.ID,
        Name:       name,
        Price:      price,
        Stock:      stock,
        ShortDescription: shortDesc,
        Slug:       slug.Make(name),
        Status:     1,
        Categories: categories, 
        CreatedAt:  time.Now(),
        UpdatedAt:  time.Now(),
    }


    file, handler, err := r.FormFile("image")
    if err == nil {
        defer file.Close()
        _ = os.MkdirAll("public/uploads", os.ModePerm)

        fileName := fmt.Sprintf("%d-%s", time.Now().Unix(), handler.Filename)
        dbPath := "uploads/" + fileName
        physicalPath := "public/" + dbPath

        dst, err := os.Create(physicalPath)
        if err == nil {
            defer dst.Close()
            io.Copy(dst, file)

            newProduct.ProductImages = append(newProduct.ProductImages, models.ProductImage{
                ID:        uuid.New().String(),
                ProductID: productID,
                Path:      dbPath,
            })
        }
    }

    err = server.DB.Create(&newProduct).Error
    if err != nil {
        fmt.Println("Gagal simpan ke DB:", err)
        http.Error(w, "Gagal menyimpan produk: "+err.Error(), http.StatusInternalServerError)
        return
    }

    http.Redirect(w, r, "/admin/products", http.StatusSeeOther)
}

func (server *Server) EditProductPage(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id := vars["id"]

    var product models.Product
   if err := server.DB.Preload("ProductImages").Where("id = ?", id).First(&product).Error; err != nil {
        http.Redirect(w, r, "/admin/products", http.StatusSeeOther)
        return
    }

    user := auth.CurrentUser(server.DB, w, r)
    _ = adminRender().HTML(w, http.StatusOK, "pages/admin_product_edit", map[string]interface{}{
        "user":    user,
        "product": product,
    })
}

func (server *Server) UpdateProduct(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id := vars["id"]


	var old models.Product
	if err := server.DB.Preload("ProductImages").
		Where("id = ?", id).
		First(&old).Error; err != nil {
		http.Redirect(w, r, "/admin/products", http.StatusSeeOther)
		return
	}

	name := r.FormValue("name")
    shortDesc := r.FormValue("short_description")


	priceStr := r.FormValue("price")
	price, err := decimal.NewFromString(priceStr)
	if err != nil {
		price = old.Price
	}

	stockStr := r.FormValue("stock")
	stock, err := strconv.Atoi(stockStr)
	if err != nil {
		stock = old.Stock
	}

	tx := server.DB.Begin()


	tx.Model(&models.Product{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"name":       name,
			"price":      price,
			"stock":      stock,
            "short_description": shortDesc,
			"slug":       slug.Make(name),
			"updated_at": time.Now(),
		})


	file, handler, err := r.FormFile("image")
	if err == nil {
		defer file.Close()


		for _, img := range old.ProductImages {
			if img.Path != "" {
				_ = os.Remove(filepath.Clean("public/" + img.Path))
			}
		}

		tx.Unscoped().
			Where("product_id = ?", id).
			Delete(&models.ProductImage{})


		_ = os.MkdirAll("public/uploads", os.ModePerm)

		fileName := fmt.Sprintf("%d-%s", time.Now().Unix(), handler.Filename)
		dbPath := "uploads/" + fileName
		physicalPath := "public/" + dbPath

		dst, err := os.Create(physicalPath)
		if err == nil {
			defer dst.Close()
			io.Copy(dst, file)

			tx.Create(&models.ProductImage{
				ID:        uuid.New().String(),
				ProductID: id,
				Path:      dbPath,
			})
		}
	}

	tx.Commit()


	http.Redirect(w, r, "/admin/products", http.StatusSeeOther)
}


func (server *Server) DeleteProduct(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    id := vars["id"]

    err := server.DB.Transaction(func(tx *gorm.DB) error {
        var product models.Product
        

        if err := tx.Where("id = ?", id).First(&product).Error; err != nil {
            return err
        }


        if err := tx.Model(&product).Association("Categories").Clear(); err != nil {
            return err
        }


        if err := tx.Where("product_id = ?", id).Delete(&models.ProductImage{}).Error; err != nil {
            return err
        }

        if err := tx.Unscoped().Delete(&product).Error; err != nil {
            return err
        }

        return nil
    })

    if err != nil {
        fmt.Println("Error hapus produk:", err)
        http.Error(w, "Gagal menghapus produk: " + err.Error(), http.StatusInternalServerError)
        return
    }

    http.Redirect(w, r, "/admin/products", http.StatusSeeOther)
}

func (server *Server) OrderDashboard(w http.ResponseWriter, r *http.Request) {
    var countCustomers, countItems, countOrders int64
    server.DB.Model(&models.OrderCustomer{}).Count(&countCustomers)
    server.DB.Model(&models.OrderItem{}).Count(&countItems)
    server.DB.Model(&models.Order{}).Count(&countOrders)

    data := map[string]interface{}{
        "countCustomers": countCustomers,
        "countItems":     countItems,
        "countOrders":    countOrders,
        "user":           auth.CurrentUser(server.DB, w, r), // Agar nama di sidebar muncul
    }


    _ = adminRender().HTML(w, http.StatusOK, "pages/admin_order_dashboard", data)
}


func (server *Server) ListCustomers(w http.ResponseWriter, r *http.Request) {
    var customers []models.OrderCustomer
    server.DB.Order("created_at desc").Find(&customers)

    data := map[string]interface{}{
        "customers": customers,
        "user":      auth.CurrentUser(server.DB, w, r),
    }

    _ = adminRender().HTML(w, http.StatusOK, "pages/admin_customers", data)
}


func (server *Server) ListOrderItems(w http.ResponseWriter, r *http.Request) {
    var items []models.OrderItem
    server.DB.Preload("Product").Order("created_at desc").Find(&items)

    data := map[string]interface{}{
        "items": items,
        "user":  auth.CurrentUser(server.DB, w, r),
    }

    _ = adminRender().HTML(w, http.StatusOK, "pages/order_item", data)
}

func (server *Server) ListOrders(w http.ResponseWriter, r *http.Request) {
    var orders []models.Order
    server.DB.Order("created_at desc").Find(&orders)

    data := map[string]interface{}{
        "orders": orders,
        "user":   auth.CurrentUser(server.DB, w, r),
    }

    _ = adminRender().HTML(w, http.StatusOK, "pages/order", data)
}

func SyncToAI(name string, desc string) {
    url := "http://localhost:8000/add-product"

    payload := ProductAI{
        Name: name,
        Desc: desc,
    }
    
    jsonData, err := json.Marshal(payload)
    if err != nil {
        return
    }

    _, err = http.Post(url, "application/json", bytes.NewBuffer(jsonData))
    if err != nil {
        fmt.Println("Gagal konek ke Python:", err)
    }
}

func (server *Server) GetCustomers(w http.ResponseWriter, r *http.Request) {
    userAdmin := auth.CurrentUser(server.DB, w, r)
    if userAdmin == nil {
        http.Redirect(w, r, "/login", http.StatusSeeOther)
        return
    }

    var users []models.User
    err := server.DB.Debug().Preload("Role").Find(&users).Error
    
    if err != nil {
        fmt.Println("Error query database:", err)
    }

    _ = adminRender().HTML(w, http.StatusOK, "pages/user", map[string]interface{}{
        "users": users, 
        "user":  userAdmin,
    })
}