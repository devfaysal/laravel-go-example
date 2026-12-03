# laravel-go-example

A Laravel for Go example using the Bangladesh Geocode package. Open **Bangladesh locations** from the home page to build an address from four linked dropdowns. The page shows English and Bangla names, loads each list from MySQL, and clears child selections when you change a parent.

## Run locally

Use Go 1.27, Node.js 24.11 or newer in the 24.x line, npm, and MySQL. Go downloads the geocode package version pinned in `go.mod`. [Bangladesh Geocode package](https://github.com/devfaysal/laravel-bangladesh-geocode-go)

Run the following commands from `laravel-go-example`. For a fresh checkout, create the environment file and generate the application key.

```sh
cp .env.example .env
go run . key:generate
```

Set `DATABASE_URL` in `.env` to a MySQL database your account can use, for example `mysql://USERNAME:PASSWORD@127.0.0.1/laravel_go_example`. Install the frontend dependencies, run the application migrations, and import the geocode data.

```sh
npm ci
go run . migrate
go run . BangladeshGeocode:setup
npm run dev
```

Open the address selector and try **Chattagram → Comilla → Debidwar → Subil**. The page displays **Subil, Debidwar, Comilla, Chattagram**. [Open the local selector](http://localhost:8000/locations)

## Routes

| GET route | Response |
| --- | --- |
| `/locations` | Inertia page with the initial divisions |
| `/locations/divisions/{division}/districts` | Districts in a division |
| `/locations/districts/{district}/upazilas` | Upazilas in a district |
| `/locations/upazilas/{upazila}/unions` | Unions in an upazila |

The child endpoints return arrays of `id`, `name`, and `bn_name` sorted by name and ID. An unknown parent returns HTTP 404.

Run `go run . BangladeshGeocode:addnew` to refresh the core data, or `go run . BangladeshGeocode:addpourashava` to include municipalities in the union dropdown.

## Verification

The feature tests use Laravel's isolated MySQL test database. The configured MySQL account needs permission to create the test database.

```sh
go test ./...
go vet ./...
npm run types:check
npm run check
npm run build
```

[MIT license](LICENSE.md)
