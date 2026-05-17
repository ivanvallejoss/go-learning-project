package queue

import (
	"context"

	"github.com/redis/go-redis/v9"
)

// EL CONTRATO
// Cualquier struct que tenga un meotod Publish con esta firma exacta sera considerado un "Queue" valido por Go
// UTILIDAD
// 1. nos permite utilizar cualquier broker en los tests sin que afecta al resto del sistema
// 2. mockear los tests de forma sencilla con una estructura que implemente Publish
type Queue interface {
	Publish(ctx context.Context, payload []byte) error
}

type Pinger interface {
	Ping(ctx context.Context) error
}

// LA IMPLEMENTACION EN EL SISTEMA
// Este struct guardara el cliente de Redis y la configuracion necesaria.
type RedisQueue struct {
	client    *redis.Client
	queueName string
}

// EL CONSTRUCTOR
// Es una buena practica en go crear una funcion "New..." para inicializar structs.
func NewRedisQueue(client *redis.Client, queueName string) *RedisQueue {
	return &RedisQueue{
		client:    client,
		queueName: queueName,
	}
}

// EL METODO (cumpliendo la interfaz)
// Al agregar este metodo a RedisQueue, automaticamente implementa la interfaz Queue.
func (r *RedisQueue) Publish(ctx context.Context, payload []byte) error {
	// Usamos r.queueName en lugar de tener el string hardcodeado
	return r.client.LPush(ctx, r.queueName, payload).Err()
}

// Al agregar este método, RedisQueue ahora implementa automáticamente
// cualquier interfaz que pida un método Ping (como queue.Pinger)
func (r *RedisQueue) Ping(ctx context.Context) error {
	// Usamos el cliente interno de Redis para hacer el ping real
	return r.client.Ping(ctx).Err()
}
