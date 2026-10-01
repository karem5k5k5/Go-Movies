# GoMovies — AI-Powered Movie Recommendation API

A Go-based REST API for managing movies, user accounts, authentication, and personalized movie recommendations.

The project combines **Go**, **Gin**, **MongoDB**, **JWT authentication**, **bcrypt password hashing**, structured request validation, and an **LLM-powered movie review/ranking workflow**.

The recommendation system uses each user's favourite genres to retrieve matching movies from MongoDB and orders the results according to their stored ranking.

---

## Overview

Go-Movies provides two main capabilities:

### Movie Management

The API supports:

* Retrieving all movies
* Retrieving a specific movie by IMDb ID
* Adding movies
* Updating movie reviews
* Storing movie genres
* Storing movie rankings

### Personalized Recommendations

Each user stores a list of favourite movie genres.

The recommendation endpoint:

1. Authenticates the user
2. Retrieves their favourite genres
3. Filters movies matching those genres
4. Sorts results using the movie ranking value
5. Limits the number of recommendations using configuration
6. Returns the personalized movie list

---

# Key Engineering Highlights

## REST API with Go and Gin

The application is built around the Gin web framework.

```
HTTP Request
      ↓
Gin Router
      ↓
Middleware
      ↓
Controller
      ↓
MongoDB
      ↓
JSON Response
```

Routes are separated into protected and unprotected groups.

## Authentication & Authorization

The project implements JWT-based authentication with server-side token tracking.

Authentication uses:

* JWT access tokens
* JWT refresh tokens
* bcrypt password hashing
* Authorization header
* Role-based authorization
* Server-side token validation

Supported roles are:

* `USER`
* `ADMIN`

### Authentication Flow

The login workflow is:

```
User Login
    ↓
Find User by Email
    ↓
Compare Password with bcrypt
    ↓
Generate Access Token
    ↓
Generate Refresh Token
    ↓
Persist Tokens
    ↓
Return Authenticated User
```

Access tokens expire after 24 hours. Refresh tokens expire after 7 days.

The JWT contains claims such as:

* User ID
* First Name
* Last Name
* Email
* Role
* Issuer
* Issued At
* Expiration

### Token Validation

Protected endpoints use authentication middleware that:

* Reads the Authorization header
* Extracts the bearer token
* Verifies the JWT signature
* Checks token expiration
* Loads the corresponding user
* Ensures the stored active token matches the supplied token
* Places user identity and role into the Gin request context

This provides both cryptographic token validation and server-side token invalidation.

## Password Security

Passwords are never stored in plaintext. The project uses `bcrypt` for password hashing and verification.

```
Plain Password
      ↓
bcrypt.GenerateFromPassword()
      ↓
Hashed Password
      ↓
MongoDB
```

During login:

```
Submitted Password
       ↓
bcrypt.CompareHashAndPassword()
       ↓
Valid / Invalid
```

## User Registration

Users register with:

* First Name
* Last Name
* Email
* Password
* Favourite Genres

The registration flow includes:

* Request parsing
* Struct validation
* Duplicate email detection
* Password hashing
* User construction through a factory
* MongoDB persistence

New users are assigned `Role = USER`.

### Factory Pattern

User creation is delegated to a dedicated factory function:

```go
factory.CreateUser(...)
```

The factory is responsible for preparing a complete User entity from the registration DTO, including:

* Generating the user identifier
* Copying user information
* Hashing the password
* Setting the default role
* Initializing token fields
* Setting timestamps

This keeps object construction separate from the controller.

## Movie Model

Movies are represented with the following structure:

```
Movie
├── IMDb ID
├── Title
├── Poster Path
├── YouTube ID
├── Genres
├── Admin Review
└── Ranking
```

Each movie contains an array of genres:

```
Genre
├── Genre ID
└── Genre Name
```

and a ranking:

```
Ranking
├── Ranking Value
└── Ranking Name
```

### Movie Validation

Movie requests use `go-playground/validator`. Validation rules cover fields such as:

* Required IMDb ID
* Required title
* Title length
* Required valid poster URL
* Required YouTube ID
* Required genres
* Required ranking data
* Valid genre fields
* Valid ranking fields

Example:

```go
type Movie struct {
    ImdbID     string
    Title      string
    PosterPath string
    YouTubeID  string
    Genre      []Genre
    Ranking    Ranking
}
```

## AI-Powered Movie Ranking

One of the main features of the project is integrating an LLM into the movie administration workflow. An administrator can submit a movie review.

The backend then:

1. Retrieves the available ranking categories
2. Builds a ranking prompt
3. Sends the review to an LLM
4. Receives the ranking category
5. Maps the returned ranking name to a numeric ranking value
6. Stores the review and ranking on the movie

The workflow is:

```
Admin Review
      ↓
Retrieve Ranking Options
      ↓
Build Prompt
      ↓
LLM
      ↓
Ranking Name
      ↓
Map Ranking Name → Ranking Value
      ↓
Update Movie
```

### AI Integration Architecture

The application uses LangChain Go's OpenAI-compatible LLM integration. The model is configured through:

```
OPENAI_API_KEY=
BASE_PROMPT_TEMPLATE=
```

The base prompt template contains the available ranking options. The generated result is then matched against the ranking documents stored in MongoDB. This allows the ranking system to be data-driven rather than hardcoding ranking categories directly into the controller logic.

### Admin Authorization

Movie review updates are restricted to administrators. The protected endpoint first authenticates the user, then checks:

```
JWT
 ↓
Extract Role
 ↓
Role == ADMIN ?
 ↓
Yes → Continue
No  → Reject
```

This prevents normal users from modifying administrator-generated movie reviews and rankings.

## Personalized Recommendation Engine

The recommendation feature is driven by user preferences. Each user stores **Favourite Genres**.

Example:

```json
[
  {
    "genre_id": 1,
    "genre_name": "Action"
  },
  {
    "genre_id": 2,
    "genre_name": "Sci-Fi"
  }
]
```

When the recommendation endpoint is called, the backend extracts those genre names and builds a MongoDB query:

```
User Favourite Genres
         ↓
      MongoDB
         ↓
Movies matching any favourite genre
         ↓
Sort by ranking_value
         ↓
Apply recommendation limit
         ↓
Return recommendations
```

The MongoDB filter is based on:

$$
\text{genre.genre\_name} \in \text{user favourite genres}
$$

### Recommendation Ranking

Recommended movies are ordered by `ranking.ranking_value` in ascending order. The number of returned recommendations is configurable through:

```
RECOMMENDED_MOVIES_LIMIT=
```

This separates recommendation configuration from application code.

## MongoDB Data Model

The project uses MongoDB through the official MongoDB Go driver. Two primary collections are used by the application:

* `users`
* `movies`

A third collection is used for ranking definitions:

* `rankings`

### User Document

```
User
├── MongoDB ID
├── User ID
├── First Name
├── Last Name
├── Email
├── Password Hash
├── Role
├── Created At
├── Updated At
├── Access Token
├── Refresh Token
└── Favourite Genres
```

### Movie Document

```
Movie
├── MongoDB ID
├── IMDb ID
├── Title
├── Poster Path
├── YouTube ID
├── Genres[]
├── Admin Review
└── Ranking
      ├── Ranking Value
      └── Ranking Name
```

### Database Access

MongoDB access is encapsulated through a database package. The project provides `ConnectDB()` for connecting to MongoDB and `OpenCollection(...)` for selecting collections.

Database configuration is read from environment variables rather than being hardcoded.

### Context & Request Timeouts

Database operations create request contexts with a timeout. For example:

```go
ctx, cancel := context.WithTimeout(c, 100*time.Second)
defer cancel()
```

This ensures database operations have an explicit execution boundary and that resources associated with the request are released when the operation finishes.

## Protected vs Unprotected Routes

Routes are intentionally separated into two groups.

### Public Routes

* `GET /movies`
* `POST /register`
* `POST /login`

### Protected Routes

* `GET /movies/:imdb_id`
* `POST /movies/`
* `PATCH /movies/admin-review/:imdb_id`
* `GET /movies/recommended`
* `POST /logout`

Protected routes use the authentication middleware.

---

## REST API

### Authentication

#### Register

* `POST /register` — Creates a new user.

Example request:

```json
{
  "first_name": "John",
  "last_name": "Doe",
  "email": "john@example.com",
  "password": "password123",
  "favourite_genres": [
    {
      "genre_id": 1,
      "genre_name": "Action"
    }
  ]
}
```

#### Login

* `POST /login` — Authenticates a user and returns the user information together with access and refresh tokens.

#### Logout

* `POST /logout` — Invalidates the currently active tokens stored for the user. Requires `Authorization: Bearer <access-token>`.

### Movie Endpoints

#### Get All Movies

* `GET /movies` — Returns the available movies.

#### Get Movie

* `GET /movies/:imdb_id` — Retrieves a movie using its IMDb identifier. Requires authentication.

#### Add Movie

* `POST /movies/` — Creates a new movie after request validation. Requires authentication.

#### Update Admin Review

* `PATCH /movies/admin-review/:imdb_id` — Updates the administrator review and uses the AI ranking workflow to assign a ranking. Requires admin authentication.

#### Get Recommendations

* `GET /movies/recommended` — Returns movies matching the authenticated user's favourite genres and ordered by ranking. Requires authentication.

### API Response Format

Responses follow a simple JSON structure.

#### Success Example

```json
{
  "success": true,
  "data": []
}
```

#### Error Example

```json
{
  "success": false,
  "message": "movie not found"
}
```

Validation errors can also include additional details describing the failed validation.

---

## Project Structure

```
.
├── controllers/
│   ├── movie_controller.go
│   └── user_controller.go
│
├── database/
│   └── database_connection.go
│
├── factory/
│   └── factory.go
│
├── middleware/
│   └── auth_middleware.go
│
├── models/
│   ├── movie_model.go
│   └── user_model.go
│
├── routes/
│   ├── protected_routes.go
│   └── unprotected_routes.go
│
├── utils/
│   ├── hash.go
│   └── token.go
│
├── go.mod
├── go.sum
├── main.go
└── README.md
```

## Architecture Overview

```
                         ┌─────────────────────┐
                         │      REST Client    │
                         └──────────┬──────────┘
                                    │
                                    ▼
                         ┌─────────────────────┐
                         │     Gin Router      │
                         └──────────┬──────────┘
                                    │
                    ┌───────────────┴────────────────┐
                    │                                │
                    ▼                                ▼
             Public Routes                    Protected Routes
                    │                                │
                    │                        JWT Middleware
                    │                                │
                    │                                ▼
                    │                           Controllers
                    │                                │
                    └───────────────┬────────────────┘
                                    │
                                    ▼
                           MongoDB Operations
                                    │
                  ┌─────────────────┴──────────────────┐
                  │                                    │
                  ▼                                    ▼
               Users                                 Movies
                                                        │
                                       ┌────────────────┴─────────────┐
                                       │                              │
                                       ▼                              ▼
                                  Recommendations                AI Ranking
                                       │                              │
                                       ▼                              ▼
                                  Genre Matching                 LLM Service
```

## Technology Stack

| Technology | Purpose |
| :--- | :--- |
| **Go** | Backend programming language |
| **Gin** | REST API framework |
| **MongoDB** | NoSQL database |
| **MongoDB Go Driver** | Database access |
| **JWT** | Authentication |
| **bcrypt** | Password hashing |
| **Go Validator** | Request validation |
| **LangChain Go** | LLM integration |
| **OpenAI-compatible LLM API** | AI-based movie ranking |
| **godotenv** | Environment configuration |

## Environment Variables

The application uses environment variables for database, authentication, recommendation, and AI configuration.

Example:

```
DATABASE_URI=
DATABASE_NAME=

JWT_SECRET=
JWT_REFRESH_SECRET=

OPENAI_API_KEY=
BASE_PROMPT_TEMPLATE=

RECOMMENDED_MOVIES_LIMIT=
```

> **Warning:** Never commit real credentials to source control.

---

## Getting Started

### Prerequisites

Install:
* Go
* MongoDB
* Git

You will also need the required environment variables configured in a `.env` file.

### Clone the Repository

```bash
git clone <repository-url>
cd Go-Movies
```

### Install Dependencies

```bash
go mod download
```

### Configure Environment Variables

Create a `.env` file in the project root and configure the required values.

### Run the Server

```bash
go run .
```

The API starts on `http://localhost:8080`. A successful request to `GET /` returns `server is live successfully`.

---

## Example Workflows

### Example Recommendation Flow

```
User
 │
 ├── Favourite Genres:
 │      ├── Action
 │      └── Sci-Fi
 │
 ▼
GET /movies/recommended
 │
 ▼
Authenticate JWT
 │
 ▼
Load User Preferences
 │
 ▼
MongoDB Query:
genre.genre_name IN ["Action", "Sci-Fi"]
 │
 ▼
Sort by ranking_value ASC
 │
 ▼
Apply RECOMMENDED_MOVIES_LIMIT
 │
 ▼
Return Recommended Movies
```

### Example AI Ranking Flow

```
Admin
 │
 │  Movie Review
 ▼
PATCH /movies/admin-review/:imdb_id
 │
 ▼
Verify JWT
 │
 ▼
Check ADMIN role
 │
 ▼
Load Ranking Categories
 │
 ▼
Build Prompt
 │
 ▼
LLM
 │
 ▼
Ranking Name
 │
 ▼
Map Ranking Name → Numeric Value
 │
 ▼
Update Movie
 │
 ▼
Return Updated Ranking
```

---

## Engineering Concepts Demonstrated

This project demonstrates practical experience with:

* Go REST API development
* Gin routing
* MongoDB integration
* MongoDB document modeling
* JWT authentication
* Access/refresh token architecture
* Server-side token invalidation
* Role-based authorization
* Password hashing with bcrypt
* Request validation
* Context cancellation and timeouts
* Factory pattern
* Environment-based configuration
* Protected route groups
* User preference modeling
* Recommendation queries
* Database-driven ranking
* LLM integration
* AI-assisted classification/ranking
* Separation of routing, middleware, controllers, models, and utilities

## What This Project Demonstrates

From a backend engineering perspective, Go-Movies goes beyond basic CRUD by combining several real-world backend concerns:

$$
\text{Authentication} + \text{Authorization} + \text{Database Modeling} + \text{User Preferences} + \text{Recommendation Logic} + \text{AI Integration} + \text{Validation} + \text{Secure Password Handling} + \text{Token Lifecycle Management}
$$

The most notable engineering workflow is the connection between user preference data, MongoDB querying, and ranking-based recommendations, alongside the integration of an LLM into an administrative content-classification workflow.

## Future Improvements

Possible improvements include:

* Introduce a dedicated service/repository layer
* Extract movie and user business logic from controllers
* Add unit and integration tests
* Add MongoDB indexes for IMDb IDs and recommendation queries
* Validate the Authorization scheme before slicing the bearer token
* Add refresh-token rotation
* Add a dedicated refresh-token endpoint
* Move authentication configuration behind a centralized configuration object
* Add structured logging
* Add API documentation with Swagger/OpenAPI
* Add pagination for movie listing
* Add advanced recommendation scoring
* Cache frequently requested recommendations
* Add automated deployment and CI/CD

## Author

**Kareem Mohamed**

Backend-focused software developer building backend systems and REST APIs with Go, Node.js, TypeScript, MongoDB, PostgreSQL, and modern backend architecture patterns.
