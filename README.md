# Market Viewer API
- rewritten [Spring Boot API](https://github.com/market-viewer/api) to Go 

# nots
## changes from spring boot api
- jwt token version is incremented only on account recover (to allow multiple logged in devices) - prevents from attatker to use the old access token