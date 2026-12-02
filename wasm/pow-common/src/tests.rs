use super::Comparison;

const DATA: [u8; 8] = [0x01, 0x23, 0x45, 0x67, 0x89, 0xab, 0xcd, 0xef];
const MATCHING: [&str; 16] = [
    "180e794c81fd20d331cd5eccaff2bf270671127c0d8be1be062d559ffe2bf825",
    "e7f186b37e02df2cce32a133500d40d8f98eed83f2741e41f9d2aa6001d407da",
    "25f82bfe9f552d06bee18b0d7c12710627bff2afcc5ecd31d320fd814c790e18",
    "da07d40160aad2f9411e74f283ed8ef9d8400d5033a132ce2cdf027eb386f1e7",
    "18709e3281bf04cb8cb37a33f54ffde4608e483eb0d1877d60b4aaf97fd41fa4",
    "e78f61cd7e40fb34734c85cc0ab0021b9f71b7c14f2e78829f4b5506802be05b",
    "a41fd47ff9aab4607d87d1b03e488e60e4fd4ff5337ab38ccb04bf81329e7018",
    "5be02b8006554b9f82782e4fc1b7719f1b02b00acc854c7334fb407ecd618fe7",
    "062d559ffe2bf825180e794c81fd20d331cd5eccaff2bf270671127c0d8be1be",
    "f9d2aa6001d407dae7f186b37e02df2cce32a133500d40d8f98eed83f2741e41",
    "0671127c0d8be1be062d559ffe2bf825180e794c81fd20d331cd5eccaff2bf27",
    "f98eed83f2741e41f9d2aa6001d407dae7f186b37e02df2cce32a133500d40d8",
    "31cd5eccaff2bf270671127c0d8be1be062d559ffe2bf825180e794c81fd20d3",
    "ce32a133500d40d8f98eed83f2741e41f9d2aa6001d407dae7f186b37e02df2c",
    "0e184c79fd81d320cd31cc5ef2af27bf71067c128b0dbee12d069f552bfe25f8",
    "f1e7b386027e2cdf32ce33a10d50d8408ef983ed74f2411ed2f960aad401da07",
];

fn decode(hex: &str) -> [u8; 32] {
    std::array::from_fn(|i| u8::from_str_radix(&hex[i * 2..i * 2 + 2], 16).unwrap())
}

fn inverse(mut bytes: [u8; 32], selector: usize) -> [u8; 32] {
    if selector & 1 != 0 {
        bytes = bytes.map(|b| !b);
    }
    match selector / 2 {
        0 => (),
        1 => bytes.reverse(),
        2 => bytes = bytes.map(u8::reverse_bits),
        3 => {
            bytes.reverse();
            bytes = bytes.map(u8::reverse_bits);
        }
        4..=6 => bytes.rotate_right((selector / 2 - 3) * 8),
        7 => {
            for i in (0..32).step_by(2) {
                bytes.swap(i, i + 1);
            }
        }
        _ => unreachable!(),
    }
    bytes
}

#[test]
fn all_behaviors_match_independent_vectors() {
    let comparison = Comparison::new(&DATA);
    for (selector, vector) in MATCHING.iter().enumerate() {
        let hash = decode(vector);
        for nonce in [
            selector as u32,
            selector as u32 + 16,
            u32::MAX - 15 + selector as u32,
        ] {
            assert!(
                comparison.matches(&hash, nonce, 256),
                "selector={selector}, nonce={nonce}"
            );
            for other in 0..16 {
                if other != selector {
                    assert!(!comparison.matches(&hash, other as u32, 256));
                }
            }
        }
    }
}

#[test]
fn every_bit_boundary_for_every_behavior() {
    let comparison = Comparison::new(&DATA);
    let target = decode(MATCHING[0]);
    for (selector, vector) in MATCHING.iter().enumerate() {
        let exact = decode(vector);
        for difficulty in 0..=256 {
            assert!(comparison.matches(&exact, selector as u32, difficulty));
        }
        for bit in 0..256 {
            let mut changed = target;
            changed[bit / 8] ^= 0x80 >> (bit % 8);
            let hash = inverse(changed, selector);
            assert!(comparison.matches(&hash, selector as u32, bit as u32));
            assert!(!comparison.matches(&hash, selector as u32, bit as u32 + 1));
        }
        for difficulty in [257, u32::MAX] {
            assert!(!comparison.matches(&exact, selector as u32, difficulty));
        }
    }
}

#[test]
fn empty_challenge_uses_identity_and_domain_separated_target() {
    let comparison = Comparison::new(&[]);
    let target = decode("e2be019add9a90d3f6e0e367733a74e802b0f4104a83adad2cdb9c2d1e7305b9");
    for nonce in [0, 1, u32::MAX] {
        assert!(comparison.matches(&target, nonce, 256));
        assert!(comparison.matches(&[255; 32], nonce, 0));
        assert!(!comparison.matches(&target, nonce, 257));
    }
}
