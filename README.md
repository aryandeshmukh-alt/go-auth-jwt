# Mini JWT-Based Authentication System

(Role-Based Authorization)

* * *

## 1\. Project Overview

This project implements a mini JWT-based authentication and authorization system using Go (Golang).

The system demonstrates how JSON Web Tokens (JWT) are:

*   Generated  
      
    
*   Signed  
      
    
*   Validated  
      
    
*   Expired  
      
    
*   Used for role-based authorization (admin vs user)  
      
    

The project is CLI-based and focuses on backend security concepts.

* * *

## 2\. Why This Project?

This assignment was created to understand:

*   How authentication works using JWT  
      
    
*   How claims are embedded inside tokens  
      
    
*   How token expiry is enforced  
      
    
*   How authorization differs from authentication  
      
    
*   How roles control access to protected actions  
      
    

JWT is widely used in real-world systems such as:

*   REST APIs  
      
    
*   Microservices  
      
    
*   Web and mobile applications  
      
    

* * *

## 3\. Features Implemented

### Core Features

*   JWT generation  
      
    
*   JWT validation  
      
    
*   Token expiry handling  
      
    
*   Signature verification  
      
    
*   Payload decoding  
      
    

### Advanced Features

*   Role-based authorization (admin vs user)  
      
    
*   Protected admin-only action  
      
    
*   Menu-driven CLI using switch-case  
      
    
*   Clear success and error messages  
      
    
*   Clean and readable code structure  
      
    

* * *

## 4\. JWT Claims Used

Each token contains the following claims:

{

  "sub": "<user-id>",

  "role": "user | admin",

  "exp": "<expiry time>"

}

  

*   sub → User identifier  
      
    
*   role → Authorization level  
      
    
*   exp → Token expiration timestamp  
      
    

* * *

## 5\. Project Folder Structure

jwt-auth-system/

│

├── main.go

├── go.mod

├── go.sum

└── README.doc

  

* * *

## 6\. How the System Works (Logic Flow)

### Step 1: Generate Token

*   User enters ID, role, and expiry time  
      
    
*   JWT is created with claims  
      
    
*   Token is signed using a secret key  
      
    
*   Token is printed on the terminal  
      
    

### Step 2: Validate Token

*   User provides a token  
      
    
*   Signature is verified  
      
    
*   Expiry is checked  
      
    
*   Claims are decoded and printed  
      
    

### Step 3: Role-Based Authorization

*   Token is validated  
      
    
*   Role is checked  
      
    
*   Only admin role can access protected action  
      
    

* * *

## 7\. Commands Used

### Initialize module

go mod init jwt-auth-system

  

### Install JWT library

go get github.com/golang-jwt/jwt/v5

  

### Run the program

go run main.go

  

* * *

## 8\. Menu Options Explained

When the program runs, the following menu appears:

1\. Generate JWT

2\. Validate JWT

3\. Admin Action (Protected)

4\. Exit

  

*   Option 1 → Creates a new JWT  
      
    
*   Option 2 → Validates an existing JWT  
      
    
*   Option 3 → Checks role-based access  
      
    
*   Option 4 → Exits the program  
      
    

* * *

## 9\. Role-Based Authorization

Two roles are supported:

### User

*   Can generate and validate tokens  
      
    
*   Cannot access admin-only actions  
      
    

### Admin

*   Can generate and validate tokens  
      
    
*   Can access protected admin actions  
      
    

Unauthorized access is rejected.

* * *

## 10\. Expiry Handling

*   Tokens expire based on user input  
      
    
*   Expired tokens are rejected  
      
    
*   System prints clear error messages  
      
    

This prevents reuse of old or stolen tokens.

* * *

## 11\. Sample Output (Dry Run Summary)

*   Valid token → “Token Valid”  
      
    
*   Expired token → “Token Invalid: expired”  
      
    
*   User accessing admin action → “Access denied”  
      
    
*   Admin accessing admin action → “Access granted”  
      
    

* * *

## 12\. Security Notes

*   Secret key is used to sign tokens  
      
    
*   Tokens cannot be modified without invalidating signature  
      
    
*   Expiry ensures limited token lifetime  
      
    
*   Role-based checks prevent privilege escalation  
      
    

* * *

## 13\. What This Assignment Demonstrates

*   Understanding of JWT internals  
      
    
*   Difference between authentication and authorization  
      
    
*   Secure token handling  
      
    
*   Clean Go programming practices  
      
    
*   Real-world backend security concepts
