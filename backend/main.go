package main
import "net/http"
func main() {
http.Handle("/", http.FileServer(http.Dir("../frontend")))
http.ListenAndServe(":8080", nil)
}
package main
import "net/http"
func main() {
http.HandleFunc("/test", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("OK")) })
http.Handle("/", http.FileServer(http.Dir("../frontend")))
http.ListenAndServe(":8080", nil)
}