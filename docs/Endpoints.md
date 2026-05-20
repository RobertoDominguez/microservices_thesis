Arquitecturas
------------------------------------------
Monolito

Una sola aplicación Go con módulos internos:

monolith/
└── internal/
    ├── auth/
    ├── products/
    ├── inventory/
    ├── orders/
    └── notifications/
Microservicios

Servicios separados:

auth-service
product-service
inventory-service
order-service
notification-service
api-gateway


Endpoints
------------------------------------------
Autenticación
POST	/api/auth/register	                Público	    Registrar usuario customer o seller
POST	/api/auth/login	                    Público	    Iniciar sesión y obtener JWT
GET	    /api/auth/me	                    Autenticado	Obtener datos del usuario autenticado
POST	/api/auth/logout	                Autenticado	Cerrar sesión / invalidar token

Productos
GET	    /api/products	                    Público	    Listar productos
GET	    /api/products?q=burger	            Público	    Buscar productos
GET	    /api/products/:id	                Público	    Ver detalle de producto
GET	    /api/products/seller/my-products	Seller	    Listar productos del vendedor autenticado
POST	/api/products	                    Seller	    Crear producto
PUT	    /api/products/:id	                Seller	    Actualizar producto propio
DELETE	/api/products/:id	                Seller	    Eliminar producto propio

Inventario
GET	    /api/inventory	                    Público	    Listar inventario
GET	    /api/inventory/:product_id	        Público	    Ver inventario de un producto
GET	    /api/inventory/seller/my-inventory	Seller	    Ver inventario de productos propios
PUT	    /api/inventory/:product_id	        Seller	    Actualizar stock de producto propio
POST	/api/inventory/:product_id/reserve	Seller	    Reservar stock manualmente
POST	/api/inventory/:product_id/release	Seller	    Liberar stock manualmente

Órdenes
POST    /api/orders	                        Customer    Crear orden
GET	    /api/orders	                        Customer    Listar órdenes del customer autenticado
GET	    /api/orders/:id	                    Customer    Ver detalle de orden
PUT	    /api/orders/:id/complete	        Customer    Completar orden
PUT	    /api/orders/:id/cancel	            Customer    Cancelar orden

Notificaciones
GET	/api/notifications	                    Autenticado Listar notificaciones del usuario
GET	/api/notifications/:id	                Autenticado Ver una notificación
PUT	/api/notifications/:id/read	            Autenticado Marcar notificación como leída
PUT	/api/notifications/read-all	            Autenticado Marcar todas como leídas



Internal Endpoints
-----------------------------------------------------------------------------------
Inventory internal API
POST	/internal/inventory	                            Crear inventario inicial desde product-service
POST	/internal/inventory/:product_id/reserve	        Reservar stock
POST	/internal/inventory/:product_id/release	        Liberar stock
POST	/internal/inventory/:product_id/commit	        Confirmar descuento definitivo