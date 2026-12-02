use sha2::{Digest, Sha256};

pub struct Comparison<'a> {
    challenge: &'a [u8],
    target: [u8; 32],
}

impl<'a> Comparison<'a> {
    pub fn new(challenge: &'a [u8]) -> Self {
        let mut hasher = Sha256::new();
        hasher.update(b"anubis-pow-target-v2");
        hasher.update(challenge);
        Self {
            challenge,
            target: hasher.finalize().into(),
        }
    }

    pub fn matches(&self, hash: &[u8; 32], nonce: u32, difficulty: u32) -> bool {
        if difficulty > 256 {
            return false;
        }
        let selector = if self.challenge.is_empty() {
            0
        } else {
            let index = nonce as usize % (self.challenge.len() * 2);
            let shift = if index & 1 == 0 { 4 } else { 0 };
            (self.challenge[index / 2] >> shift) & 15
        };
        let mut remaining = difficulty;
        for i in 0..32 {
            if remaining == 0 {
                return true;
            }
            let mut byte = match selector / 2 {
                0 => hash[i],
                1 => hash[31 - i],
                2 => hash[i].reverse_bits(),
                3 => hash[31 - i].reverse_bits(),
                4 => hash[(i + 8) % 32],
                5 => hash[(i + 16) % 32],
                6 => hash[(i + 24) % 32],
                7 => hash[i ^ 1],
                _ => unreachable!(),
            };
            if selector & 1 != 0 {
                byte = !byte;
            }
            let bits = remaining.min(8);
            let mask = 0xffu8 << (8 - bits);
            if (byte ^ self.target[i]) & mask != 0 {
                return false;
            }
            remaining -= bits;
        }
        true
    }
}

#[cfg(test)]
mod tests;
