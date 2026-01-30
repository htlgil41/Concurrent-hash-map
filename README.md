# Concurrent Hash Map

Lo que se ha desarrollado es un **Concurrent Hash Map** utilizando una técnica avanzada llamada Sharding (o particionamiento).

Es una solución elegante para evitar el cuello de botella que ocurre cuando muchos hilos (goroutines) intentan acceder a un solo mapa al mismo tiempo.

# ¿Cómo funciona?

**Hashing:** Cuando quieres guardar una llave (ej. "usr_5"), el método **GenerateIndex** aplica un algoritmo (una variante de FNV-1a) para convertir ese texto en un número.

**Distribución:** Ese número determina en qué "shards" caerá el dato.

**Concurrencia:** Si la Goroutine A escribe en el Shard 1 y la Goroutine B escribe en el Shard 2, no se bloquean entre sí. Esto multiplica el rendimiento en sistemas con muchos núcleos.

# Puntos fuertes

**Escalabilidad (Lock Contention):** Al usar 32 shards, reduces la probabilidad de colisiones de bloqueo en un 3200% aproximadamente en comparación con un mapa simple.

**Uso de sync.RWMutex:** Es un acierto total. Permir que múltiples lectores accedan simultáneamente al mismo shard, bloqueando solo cuando hay una escritura.

# Ejemplos de Aplicación en Proyectos Reales

- **Web Scraper:** Si estás descargando 100 páginas a la vez y quieres contar cuántas veces aparece una palabra, este mapa evitará que el programa falle al guardar los resultados.

- **Caché Local:** Un sistema simple de almacenamiento en memoria para una herramienta que procesa archivos JSON pesados.

- **Gestión de Sesiones:** Imagina un servidor de chat donde guardas quién está conectado.

- **Limitador de Tasa (Rate Limiter):** Para contar cuántas peticiones hace una IP por segundo y decidir si bloquearla o no.

- **In-Memory Database (Estilo Redis):** Los motores de bases de datos de alto rendimiento usan sharding para manejar millones de operaciones por segundo.

![Logo](https://academy.bit2me.com/wp-content/uploads/2018/08/23_hash.webp)

# Hash Fowler-Noll-Vo (FNV)

El hash Fowler-Noll-Vo (FNV) es un algoritmo de función hash no criptográfica rápido y de alto rendimiento, diseñado por Glenn Fowler, Landon Curt Noll y Kiem-Phong Vo. 

Es ideal para tablas hash, sumas de comprobación y búsqueda rápida de datos, gracias a su excelente dispersión y simplicidad en la implementación. 

# Características principales

- **No criptográfico:** Está diseñado para la unicidad y velocidad, no para la seguridad, por lo que no debe utilizarse para proteger datos.

- **Versiones:** Las versiones actuales más utilizadas son FNV-1 y FNV-1a, siendo FNV-1a la más recomendada.

- **Funcionamiento:** Procesa los datos byte a byte, multiplicando por un número primo FNV y aplicando XOR con el valor actual.

- **Tamaños:** Puede generar hashes de 32, 64, 128, 256, 512, u 1024 bits.

- **Uso común:** Muy útil para hashes de URL, direcciones IP, nombres de host y estructuras de datos en memoria.

FNV es especialmente valorado por su capacidad para procesar datos pequeños y medianos de manera eficiente, siendo una alternativa rápida en comparación con otros algoritmos como Murmur3.