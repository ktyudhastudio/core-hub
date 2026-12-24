package seeders

import laravel "go.laravel.com"

// All runs in order: users are given roles, so access comes first.
var All = []laravel.Seeder{
	{Name: "access", Run: access, WithoutEvents: true},
	{Name: "users", Run: users, WithoutEvents: true},
}
