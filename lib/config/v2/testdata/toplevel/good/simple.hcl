version = 2

honeypot {
  enabled        = true
  implementation = "naive"
}

status_codes {
  challenge = 200
  deny      = 200
  honeypot  = 200
}