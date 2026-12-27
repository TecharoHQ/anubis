version = 2

honeypot {
  enabled        = true
  implementation = "taco salad"
}

status_codes {
  challenge = 200
  deny      = 200
  honeypot  = 200
}