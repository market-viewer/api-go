# next
- the create screen needs to check if the user have the requiered api keys (for crypto and stock)
- update single screen (need the api key handling to check if the symbols are correct)
- create /user routes

# in the future
- add SSO
- add open-api
- caching third party reponses (like the invalid and valid asset names)

# change in the android app 
- enums values? now they are lower case (time format changed), dont know if they are hardcoded or the device fetches them
- default backend url is different (market-viewer-api.jotalac.dev)
- the show api keys with its values endpoints is not implemented, i think not needed and i exposes the raw api keys to anyone who has the account access