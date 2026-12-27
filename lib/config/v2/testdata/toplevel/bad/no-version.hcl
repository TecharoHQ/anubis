status_codes {
  challenge = 200
  deny      = 200
  honeypot  = 200
}

honeypot {
  enabled        = true
  implementation = "naive"
}
