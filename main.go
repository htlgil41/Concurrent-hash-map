package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {

	fmt.Println("Concurrent Hash Map")
	shards := GenerateShards(32)
	var w sync.WaitGroup

	for i := 0; i < 600; i++ {

		w.Add(1)
		go func(ii int) {

			defer w.Done()
			key := fmt.Sprintf("usr_%d", ii)
			value := Cliente{
				nombre: "Aaron",
				code:   fmt.Sprintf("code_%d", ii),
			}

			shards.SetShards(key, value)
			time.Sleep(250 * time.Millisecond)
		}(i)
	}

	w.Wait()
	user_searhc := "usr_5"
	cliente, is_empty := shards.GetShards(user_searhc)
	if is_empty {

		fmt.Println("No existe ningun cliente en al shard con la clave")
		return
	}

	fmt.Printf("Nombre %q - Codigo %q\n", cliente.nombre, cliente.code)
}

type Cliente struct {
	code   string
	nombre string
}

type ShardsClientes struct {
	sync.RWMutex
	clientes map[string]Cliente
}

type Shards []*ShardsClientes

func GenerateShards(c int) *Shards {

	shards := make(Shards, c)
	for i := 0; i < c; i++ {
		shards[i] = &ShardsClientes{
			clientes: map[string]Cliente{},
		}
	}

	return &shards
}

func (s Shards) GenerateIndex(k string) int {

	shards := uint32(2166136261)
	for i := 0; i < len(k); i++ {
		shards ^= uint32(k[i])
		shards *= 16777619
	}

	return int(shards & uint32(len(s)-1))
}

func (s Shards) GetShards(k string) (Cliente, bool) {

	shards := s[s.GenerateIndex(k)]
	shards.RLock()
	defer shards.RUnlock()

	c := shards.clientes[k]
	return c, c == (Cliente{})
}

func (s Shards) SetShards(k string, v Cliente) {

	shards := s[s.GenerateIndex(k)]
	shards.Lock()
	defer shards.Unlock()

	shards.clientes[k] = v
}
