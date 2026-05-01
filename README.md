# parkly
Parkly is a car-driver friendly mobile marketplace for discovering, booking, and renting parking spots in real time. Built with React Native for iOS, it features an interactive map explorer with live price badges, smart filters, instant reservations, and native Apple CarPlay support for hands-free in-car parking discovery.

# Features
- **Interactive Map Explorer**: Browse available parking spots with real-time price badges and availability indicators.
- **Smart Filters**: Refine your search by price, distance, amenities, and user
ratings to find the perfect parking spot.
- **Instant Reservations**: Book your parking spot with a single tap and receive instant confirmation.
- **Apple CarPlay Support**: Access Parkly's features directly from your car's dashboard
- **User Reviews and Ratings**: Read reviews and ratings from other users to make informed decisions about where to park.
- **Secure Payments**: Pay for your parking spot securely through the app using various payment methods
- **Real-Time Availability**: Get up-to-date information on parking spot availability to avoid wasted trips.
- **Personalized Recommendations**: Receive parking spot suggestions based on your preferences and past bookings.
- **Multi-City Support**: Find parking spots in multiple cities across the country, making it easy to park wherever you go.

# Installation
To install Parkly, follow these steps:
1. Clone the repository:
```bash
    git clone https://github.com/PureTeamLead/parkly.git
```

2. Navigate to the project directory:
```bash
    cd parkly
```

3. Start up the backend server via Docker:

**IMPORTANT**: Files .env.example and configs/config.yaml.example are provided as templates for the required environment variables and configurations. Make sure to fill them out before starting the backend server.

```bash
    cd backend
    mv configs/config.example.yaml configs/config.yaml
    mv .env.example .env
    make docker-up
```
Or via go run:
```bash
    cd backend
    go mod tidy
    make run-web
```

Run tests:
```bash
    make test
```

4. Start up the React Native app:
```bash

```

