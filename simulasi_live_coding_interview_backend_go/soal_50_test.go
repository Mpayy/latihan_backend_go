package main

import (
	"fmt"
	"strings"
	"testing"
)

// Soal 50: Router dengan Parameter Path

// Review trie (soal 21) dalam bentuk praktis yang akrab buat kamu dari proyek e-commerce. Sebuah web framework perlu mencocokkan path request ke handler, dan mengambil parameter dari path.

// go
// type Router struct {
//     // isi sendiri
// }

// func NewRouter() *Router
// func (r *Router) Add(pattern string, handler string)
// func (r *Router) Match(path string) (handler string, params map[string]string, ok bool)

// Segmen pola yang diawali : adalah parameter yang cocok dengan satu segmen apa pun (misalnya :id). Segmen lain harus cocok persis.

// Aturan prioritas: segmen statis dicoba lebih dulu daripada parameter. Kalau cabang statis ternyata buntu di tengah jalan, Match harus mundur dan mencoba cabang parameter pada tingkat yang sama.

// Contoh:

// Add("/users",                      "listUsers")
// Add("/users/:id",                  "getUser")
// Add("/users/me/settings",          "mySettings")
// Add("/users/:id/orders/:orderID",  "getOrder")

// Match("/users")                  → "listUsers", {}, true
// Match("/users/42")               → "getUser", {id: 42}, true
// Match("/users/me/settings")      → "mySettings", {}, true
// Match("/users/me/orders/7")      → "getOrder", {id: me, orderID: 7}, true
//                                    // cabang statis "me" buntu, mundur ke :id
// Match("/products")               → "", nil, false

// Hal yang tidak disebut sengaja tidak dijelaskan (path kosong atau tanpa garis miring awal, garis miring di akhir, pola ganda, nama parameter berbeda di posisi yang sama, thread-safety). Itu bagian clarifying question-mu.

// Format satu pesan: clarifying question, pendekatan, kode, dan Big-O. Di pendekatanmu, jelaskan:

// Isi satu node dan bagaimana anak statis dan anak parameter disimpan.
// Bagaimana Match mundur, dan bagaimana kamu mencegah parameter dari cabang yang gagal ikut bocor ke hasil.
// Waktu terburuk Match dengan adanya mundur.

// Kalau buntu, tulis "hint 1".

type route struct {
	handler   string
	statis    map[string]*route
	params    map[string]*route
	paramName string
}

type Router struct {
	route *route
}

func NewRouter() *Router {
	return &Router{
		route: &route{
			statis: make(map[string]*route),
			params: make(map[string]*route),
		},
	}
}

func (r *Router) Add(pattern string, handler string) {
	trimmed := strings.Trim(pattern, "/")
	curr := r.route

	if trimmed != "" {
		for seg := range strings.SplitSeq(trimmed, "/") {
			if strings.HasPrefix(seg, ":") {
				paramName := strings.TrimPrefix(seg, ":")
				next, exists := curr.params[paramName]
				if !exists {
					next = &route{
						statis:    make(map[string]*route),
						params:    make(map[string]*route),
						paramName: paramName,
					}
					curr.params[paramName] = next
				}
				curr = next
			} else {
				next, exists := curr.statis[seg]
				if !exists {
					next = &route{
						statis: make(map[string]*route),
						params: make(map[string]*route),
					}
					curr.statis[seg] = next
				}
				curr = next
			}
		}
	}

	curr.handler = handler
}

func (r *Router) Match(path string) (handler string, params map[string]string, ok bool) {
	trimmed := strings.Trim(path, "/")
	var segments []string
	if trimmed != "" {
		segments = strings.Split(trimmed, "/")
	}

	matchedParams := make(map[string]string)
	h, matched := matchAt(r.route, segments, 0, matchedParams)
	if !matched {
		return "", nil, false
	}
	return h, matchedParams, true
}

func matchAt(node *route, segments []string, idx int, params map[string]string) (string, bool) {
	if idx == len(segments) {
		if node.handler != "" {
			return node.handler, true
		}
		return "", false
	}

	seg := segments[idx]

	// 1. Prioritas: coba cabang statis dulu
	if staticChild, exists := node.statis[seg]; exists {
		if h, ok := matchAt(staticChild, segments, idx+1, params); ok {
			return h, true
		}
	}

	// 2. Mundur (backtrack): coba setiap cabang parameter
	for _, paramChild := range node.params {
		key := paramChild.paramName
		prevVal, hadPrev := params[key]
		params[key] = seg

		if h, ok := matchAt(paramChild, segments, idx+1, params); ok {
			return h, true
		}

		// Batalkan perubahan jika cabang parameter ini gagal
		if hadPrev {
			params[key] = prevVal
		} else {
			delete(params, key)
		}
	}

	return "", false
}

func TestNewRouter(t *testing.T) {
	router := NewRouter()
	router.Add("/users", "listUsers")
	router.Add("/users/:id", "getUser")
	router.Add("/users/me/settings", "mySettings")
	router.Add("/users/:id/orders/:orderID", "getOrder")

	fmt.Println(router.Match("/users"))             // → "listUsers", {}, true
	fmt.Println(router.Match("/users/42"))          // → "getUser", {id: 42}, true
	fmt.Println(router.Match("/users/me/settings")) // → "mySettings", {}, true
	fmt.Println(router.Match("/users/me/orders/7")) // → "getOrder", {id: me, orderID: 7}, true
	// cabang statis "me" buntu, mundur ke :id
	fmt.Println(router.Match("/products")) // → "", nil, false
}
