# caddy-anubis

caddy-anubis is a caddy module that loads anubis as a middleware. [@daegalus' codebase](https://github.com/daegalus/caddy-anubis) is the origin of the current implementation, and new configuration options were added.

## Usage

Just add an `anubis` directive inside any `route` directive.

There is an optional `target` field to do a temporary (302) redirect to another url. Without it, anubis executes the next directive.

Example:

```caddy

:80 {
	route {
	    anubis
  
	    # or

	    anubis {
		   target https://qwant.com
	    }
		
		root /web
		file_server
		try_files {path} index.html
	}
}
```

## Credits

- [@daegalus' caddy-anubis](https://github.com/daegalus/caddy-anubis), the caddy module that was used as a base.
