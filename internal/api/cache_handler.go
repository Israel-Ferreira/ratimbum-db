package api

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/Israel-Ferreira/ratimbum-db/internal/cache"
	"github.com/Israel-Ferreira/ratimbum-db/internal/schemas"
)

type CacheHandler struct {
	cache *cache.Cache
}

func (ch *CacheHandler) GetItemFromCache(rw http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	key := query.Get("key")

	if key == "" {
		rw.WriteHeader(http.StatusBadRequest)
		return
	}

	item, exists := ch.cache.GetItem(key)

	log.Println(item)

	if !exists {
		log.Printf("ERRO: Key %s not found on Cache; Please try in another moment \n", key)
		http.Error(rw, "Key not found", http.StatusNotFound)
		return
	}

	rw.Write([]byte(item))

}

func (ch *CacheHandler) SetItem(rw http.ResponseWriter, r *http.Request) {
	var itemSchema schemas.ItemSchema

	if err := json.NewDecoder(r.Body).Decode(&itemSchema); err != nil {
		http.Error(rw, "", http.StatusInternalServerError)
		return
	}

	ch.cache.SetItem(itemSchema.Key, itemSchema.Value, 1*time.Minute)

	rw.WriteHeader(http.StatusCreated)
}

func (ch *CacheHandler) RemoveItem(rw http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	key := query.Get("key")

	if key == "" {
		rw.WriteHeader(http.StatusBadRequest)
		return
	}

	isDeleted := ch.cache.Delete(key)

	if !isDeleted {
		http.Error(rw, "Key not found", http.StatusNotFound)
		return
	}

	rw.WriteHeader(http.StatusNoContent)
}



func NewCacheHandler(cache *cache.Cache) *CacheHandler {
	return &CacheHandler{
		cache: cache,
	}
}
