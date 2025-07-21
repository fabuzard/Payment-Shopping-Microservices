How to run the app :

use docker composewith:
docker-compose up --build


how to test grpc:
-import proto
-use the port: localhost:50051
-Login first and get the token

-Create payment:
 add token: with Bearer <token>
 sample message:
 {
    "email": "input email",
    "amount": 20
}

-Get Payments
  add token: with Bearer <token>

-Get Payment by id
  add token: with Bearer <token>
  sample message:
{
  "id": "6873cc7057d115a1ac1fa0b4"
}


-Delete payment by id 
 add token: with Bearer <token>
 sample message:
 
{
  "id": "6873cc7057d115a1ac1fa0b4"
}



Deployed on public static url: 35.219.126.117