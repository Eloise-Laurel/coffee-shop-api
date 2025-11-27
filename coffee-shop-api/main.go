package main

import (
	"coffee-shop-api/models"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

// Base de données en mémoire
var drinks []models.Drink
var orders []models.Order
var orderCounter int = 1

// GET /menu - Récupérer le menu complet
func getMenu(w http.ResponseWriter, r *http.Request) {
	// TODO:
	// 1. Définir le header Content-Type à application/json
	w.Header().Set("Content-Type", "application/json")
	// 2. Encoder et retourner le slice drinks en JSON

	json.NewEncoder(w).Encode(drinks)
}

// GET /menu/{id} - Récupérer une boisson spécifique
func getDrink(w http.ResponseWriter, r *http.Request) {
	// TODO:
	// 1. Définir le header Content-Type
	w.Header().Set("Content-Type", "application/json")
	// 2. Récupérer l'ID depuis les variables de route (mux.Vars)
	vars := mux.Vars(r)
	id := vars["id"]
	//fmt.Fprintf(w, "User ID: %s", id)
	// 3. Parcourir le slice drinks
	for _, value := range drinks {
		// 4. Si trouvé : encoder et retourner la boisson
		if value.ID == id {
			json.NewEncoder(w).Encode(value)
			return
		} else {
			http.Error(w, "Drink not found", http.StatusNotFound)
		}
	}

}

// POST /orders - Créer une nouvelle commande
func createOrder(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// 1. Décoder le corps JSON
	var input models.OrderInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	// 2. Vérifier que la boisson existe
	var drinkFound *models.Drink
	for _, drink := range drinks {
		if drink.ID == input.DrinkID {
			drinkFound = &drink
			break
		}
	}

	if drinkFound == nil {
		http.Error(w, "Unknown drink ID", http.StatusBadRequest)
		return
	}

	// 3. Créer l'objet Order
	order := models.Order{
		ID:        fmt.Sprintf("ORD-%03d", orderCounter),
		DrinkID:   drinkFound.ID,
		DrinkName: drinkFound.Name,
		Size:      input.Size,
		Status:    models.StatusPending,
		OrderedAt: time.Now(),
	}

	// 4. Calculer le prix total
	order.TotalPrice = calculatePrice(drinkFound.BasePrice, input.Size, input.Quantity)

	// 5. Sauvegarder la commande
	orders = append(orders, order)
	orderCounter++

	// 6. Retourner la commande créée
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(order)
}

func calculatePrice(basePrice float64, size string, extras []string) float64 {
	price := basePrice

	// Ajustement selon la taille
	switch size {
	case "small":
		price *= 0.8
	case "medium":
		price *= 1.0
	case "large":
		price *= 1.3
	}

	// Ajouter 0.50€ par extra
	price += float64(len(extras)) * 0.50

	return price
}

func getOrders(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orders)
}

func getOrder(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// 1. Récupérer l'ID de la route
	vars := mux.Vars(r)
	id := vars["id"]

	// 2. Chercher dans le slice orders
	for _, order := range orders {
		if order.ID == id {
			json.NewEncoder(w).Encode(order)
			return
		}
	}

	// 3. Si non trouvée
	http.Error(w, "Order not found", http.StatusNotFound)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func updateOrderStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// 1. Récupérer l'ID depuis la route
	vars := mux.Vars(r)
	id := vars["id"]

	// 2. Struct temporaire pour décoder le statut envoyé
	var payload struct {
		Status string `json:"status"`
	}

	// 3. Décoder le JSON
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	// 4. Rechercher la commande
	for i, order := range orders {
		if order.ID == id {

			// conversion STRING → OrderStatus
			orders[i].Status = models.OrderStatus(payload.Status)

			json.NewEncoder(w).Encode(orders[i])
			return
		}
	}

	// 7. Si non trouvée
	http.Error(w, "Order not found", http.StatusNotFound)
}

func deleteOrder(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// 1. Récupérer l'ID depuis la route
	vars := mux.Vars(r)
	id := vars["id"]

	// 2. Parcourir orders avec index
	for i, order := range orders {
		if order.ID == id {

			// 3.a Vérifier le statut
			if order.Status == models.StatusPickedUp {
				http.Error(w, "Cannot delete an order that was already picked up", http.StatusBadRequest)
				return
			}

			// 3.c Supprimer du slice
			orders = append(orders[:i], orders[i+1:]...)

			// 3.d Retourner 204 No Content
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	// 4. Si non trouvée
	http.Error(w, "Order not found", http.StatusNotFound)
}

func main() {
	// TODO 1 : Initialiser le slice drinks avec au moins 5-6 boissons
	// Exemples : Espresso (2.50€), Cappuccino (3.50€), Latte (4.00€),
	//            Americano (3.00€), Green Tea (2.50€), Iced Coffee (4.50€)
	drinks = []models.Drink{
		{ID: "1", Name: "Expresso", Category: "coffee", BasePrice: 2.50},
		{ID: "2", Name: "Cappuccino", Category: "coffee", BasePrice: 3.50},
		{ID: "3", Name: "Latte", Category: "coffee", BasePrice: 4.00},
		{ID: "4", Name: "Americano", Category: "coffee", BasePrice: 3.00},
		{ID: "5", Name: "Green Tea", Category: "tea", BasePrice: 2.50},
		{ID: "6", Name: "Iced Coffee", Category: "cold", BasePrice: 4.50},
	}

	// TODO 2 : Créer le routeur Mux
	r := mux.NewRouter()
	// TODO 3 : Définir les routes :
	//   GET    /menu
	r.HandleFunc("/menu", getMenu).Methods("GET")
	//   GET    /menu/{id}
	r.HandleFunc("/menu{id}", getDrink).Methods("GET")
	//   GET    /orders
	//   GET    /orders/{id}
	r.HandleFunc("/orders", getOrders).Methods("GET")
	r.HandleFunc("/orders/{id}", getOrder).Methods("GET")
	//   POST   /orders

	//   PATCH  /orders/{id}/status
	r.HandleFunc("/orders/{id}/status", updateOrderStatus).Methods("PATCH")

	//   DELETE /orders/{id}
	r.HandleFunc("/orders/{id}", deleteOrder).Methods("DELETE")

	// TODO 4 : (Optionnel) Ajouter une route GET / pour un message de bienvenue

	// TODO 5 : Afficher un message indiquant que le serveur démarre
	fmt.Println(("Serveur démarré"))
	// TODO 6 : Démarrer le serveur sur le port 8080
	http.ListenAndServe(":8080", corsMiddleware(r))
}
