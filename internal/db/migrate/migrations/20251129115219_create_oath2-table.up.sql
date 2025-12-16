CREATE TABLE IF NOT EXISTS user_providers(
   user_id INT NOT NULL,
   providers_name VARCHAR (50) NOT NULL,
   providers_user_id VARCHAR(255) NOT NULL UNIQUE,
   refresh_token VARCHAR(255) , 
   update_at TIMESTAMP NULL,
   access_token_expired TIMESTAMP,

    PRIMARY KEY (providers_user_id),
    FOREIGN KEY (user_id) REFERENCES users(user_id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS userOauth_providers(
   user_id INT NOT NULL,
   providers_name VARCHAR (50) NOT NULL,
   providers_user_id VARCHAR(255) NOT NULL UNIQUE,
   refresh_token VARCHAR(255) , 
   update_at TIMESTAMP NULL,
   access_token_expired TIMESTAMP,

    PRIMARY KEY (providers_user_id),
    FOREIGN KEY (user_id) REFERENCES usersOauth(user_id) ON DELETE CASCADE
);



