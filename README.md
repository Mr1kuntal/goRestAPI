# Rest API

### v1 
- at first i build this with in memory, i used map[] for storing users
- also tested concurrency, its working by using client/main.go

### v2
- added postgres db
- added migrations file
- added db interface , so that any db can be used

### v3
- added gracefull shutdown
- added http.server
- configured postgres connection pool
- added middleware Recovery, CORS, RequestId, Logging, Ratelimiter

### v4
- added jwt based athentication and authorization

### Cookie authentication

Access and refresh tokens are HttpOnly cookies; API clients must send requests
with credentials enabled. The access cookie expires after 15 minutes and the
refresh cookie is rotated on `POST /auth/refresh`. No token is returned in JSON.
The server listens on `http://localhost:8080`.

Set `FRONTEND_ORIGIN` to the exact React origin. Production must set
`APP_ENV=production` (which forces secure cookies) and use HTTPS. State-changing
requests are origin-checked to mitigate CSRF.
