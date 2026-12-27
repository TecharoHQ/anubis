version = 2

logging {
  sink  = "stdio"
  level = "INFO+1"
  asn   = false
}

geoip {
  asn {
    path = "./var/GeoLite2-ASN.mmdb"
  }

  country {
    path          = "./var/GeoLite2-Country.mmdb"
    country_field = "country"
  }
}

impressum {
  footer = "<p>Hosted by Techaro</p>"

  page {
    title = "Legal notice"
    body  = "<p>Contact us</p>"
  }
}


opengraph {
  enabled       = true
  consider_host = false
  ttl           = "24h"
}

metrics {
  bind    = ":9090"
  network = "tcp"
}

store "memory" {}

honeypot {
  enabled        = true
  implementation = "naive"
}

status_codes {
  challenge = 200
  deny      = 200
  honeypot  = 200
}