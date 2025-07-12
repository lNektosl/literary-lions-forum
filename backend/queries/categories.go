package queries

import (
	"forum/backend/database"
	"forum/data"
)

func CreateCategory(name string) error {
	query := `INSERT INTO categories (name) VALUES (?)`

	db := database.GetDB()
	_, err := db.Exec(query, name)
	return err
}

// GetAllCategories - Get all categories from database
func GetAllCategories() ([]data.Category, error) {
    // This SQL gets all categories, sorted by name
    query := `SELECT id, name FROM categories ORDER BY name`
    
    // Get database connection
    db := database.GetDB()
    
    // Execute the query
    rows, err := db.Query(query)
    if err != nil {
        return nil, err
    }
    defer rows.Close() // Always close rows when done
    
    // Create empty slice to store categories
    var categories []data.Category
    
    // Loop through each row returned by the database
    for rows.Next() {
        var category data.Category
        
        // Copy data from database row into our struct
        err := rows.Scan(&category.ID, &category.Name)
        if err != nil {
            return nil, err
        }
        
        // Add this category to our slice
        categories = append(categories, category)
    }
    
    // Return all categories we found
    return categories, nil
}

func AddCategoryToPost(postID, categoryID uint64) error {
	query := `INSERT OR IGNORE INTO post_categories (post_id, category_id) VALUES (?, ?)`
	// Get database connection
	db := database.GetDB()
	
	// Execute the SQL with post ID and category ID
	_, err := db.Exec(query, postID, categoryID)
	
	return err
}

func GetPostsByCategory(categoryID uint64) ([]data.Post, error) {
    // This SQL joins posts with post_categories table
    // It finds all posts that are linked to the specified category
    query := `
        SELECT p.id, p.user_id, p.title, p.content, p.created_at,0 as likes, 0 as dislikes
        FROM posts p
        JOIN post_categories pc ON p.id = pc.post_id
        WHERE pc.category_id = ?
        ORDER BY p.created_at DESC
    `
    
    // Get database connection
    db := database.GetDB()
    
    // Execute query with the category ID
    rows, err := db.Query(query, categoryID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()
    
    // Create empty slice to store posts
    var posts []data.Post
    
    // Loop through each post returned
    for rows.Next() {
        var post data.Post
        
        // Copy data from database row into our struct
        err := rows.Scan(&post.ID, &post.UserID, &post.Title, &post.Content,&post.CreatedAt, &post.Likes, &post.Dislikes)
        if err != nil {
            return nil, err
        }
        
        // Add this post to our slice
        posts = append(posts, post)
    }
    
    // Return all posts we found
    return posts, nil
}

// BONUS: Add some default categories to your database
func SeedDefaultCategories() error {
    defaultCategories := []string{"News", "Discussion", "Creative", "Reviews", "General"}
    
    for _, categoryName := range defaultCategories {
        CreateCategory(categoryName) // Ignores duplicates due to UNIQUE constraint
    }
    
    return nil
}