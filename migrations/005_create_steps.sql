CREATE TABLE IF NOT EXISTS steps (
    id           INT AUTO_INCREMENT PRIMARY KEY,
    recipe_id    INT NOT NULL,
    step_number  INT NOT NULL,
    instruction  TEXT NOT NULL,
    UNIQUE KEY uq_steps_recipe_step_number (recipe_id, step_number),
    CONSTRAINT fk_steps_recipe FOREIGN KEY (recipe_id) REFERENCES recipes(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
