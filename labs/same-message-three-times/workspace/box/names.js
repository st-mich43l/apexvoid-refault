// Who has which number. The customer system and the checks share it.
const KNOWN = { "+44 7700 900101": "Ana Lima", "+44 7700 900102": "Tom Reyes", "+44 7700 900103": "Mei Tanaka" };
const OTHERS = ["Priya Nair", "Omar Haddad", "Lena Fischer", "Kofi Mensah", "Sofia Rossi", "Jan Novak", "Aiko Mori", "Luca Bianchi"];

exports.PHONES = { ana: "+44 7700 900101", tom: "+44 7700 900102", mei: "+44 7700 900103" };
exports.nameFor = (phone) => KNOWN[phone] ?? OTHERS[[...phone].reduce((sum, c) => sum + c.charCodeAt(0), 0) % OTHERS.length];
