CREATE TABLE IF NOT EXISTS users(
   user_id serial PRIMARY KEY,
   name VARCHAR (50) NOT NULL,
   email VARCHAR (255)UNIQUE NOT NULL,
   picture VARCHAR (255),
   password NOT NULL ,
   update_at TIMESTAMP DEFAULT NOW(),
   created_at TIMESTAMP DEFAULT NOW()
);


CREATE TABLE IF NOT EXISTS usersOauth {
   user_id serial PRIMARY KEY,
   name VARCHAR (50) NOT NULL,
   email VARCHAR (255)UNIQUE NOT NULL,
   picture VARCHAR (255),
   password TEXT ,
   update_at TIMESTAMP DEFAULT NOW(),
   created_at TIMESTAMP DEFAULT NOW()
}