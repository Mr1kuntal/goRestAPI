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