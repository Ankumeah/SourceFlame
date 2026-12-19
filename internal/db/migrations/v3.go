package migrations

// Removes the `email` field from the `users` table
var v3 = migration{
	version: 3,
	queries: []string{
		`
      DROP INDEX users_email_unique;
    `,
		`
      ALTER TABLE users
      DROP COLUMN email;
    `,
	},
}

func init() {
	migrations = append(migrations, v3)
}
