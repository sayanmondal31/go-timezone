package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call27(lat, lng float64) int {
	if lng < 105.915805 {
		if lng < 100.300923 {
			if lng < 97.134961 {
				if lng < 81.912012 {
					return 230
				} else if lat < -5.446921 {
					return 243
				} else {
					return 381
				}
			} else if lat < 5.464190 {
				if lat < 4.176873 {
					if tzpolygon.Poly[1803].Contains(lat, lng) {
						return 243
					} else {
						return 253
					}
				} else if lng < 99.574355 {
					return 243
				} else {
					return 253
				}
			} else if lng < 99.504759 {
				if tzpolygon.Poly[1804].Contains(lat, lng) {
					return 253
				} else {
					return 223
				}
			} else {
				if tzpolygon.Poly[1805].Contains(lat, lng) {
					return 223
				} else {
					return 253
				}
			}
		} else if lat < 3.527061 {
			if lat < -10.211475 {
				return 380
			} else if lat < -1.935469 {
				return 243
			} else {
				if tzpolygon.Poly[1806].Contains(lat, lng) {
					return 243
				}
				if tzpolygon.Poly[1807].Contains(lat, lng) {
					return 277
				}
				if tzpolygon.Poly[1808].Contains(lat, lng) {
					return 277
				} else {
					return 253
				}
			}
		} else if lng < 100.673031 {
			if tzpolygon.Poly[1809].Contains(lat, lng) {
				return 223
			} else {
				return 253
			}
		} else {
			if tzpolygon.Poly[1810].Contains(lat, lng) {
				return 223
			} else {
				return 253
			}
		}
	} else if lng < 127.805486 {
		if lng < 116.484180 {
			if lat < 5.101186 {
				if lat < -5.413892 {
					if tzpolygon.Poly[1811].Contains(lat, lng) {
						return 258
					} else {
						return 243
					}
				} else if lng < 111.199993 {
					if lat < -0.211034 {
						if tzpolygon.Poly[1812].Contains(lat, lng) {
							return 267
						} else {
							return 243
						}
					} else if lng < 108.557899 {
						if tzpolygon.Poly[1813].Contains(lat, lng) {
							return 267
						} else {
							return 243
						}
					} else if lat < 1.983621 {
						if tzpolygon.Poly[1814].Contains(lat, lng) {
							return 243
						}
						if tzpolygon.Poly[1815].Contains(lat, lng) {
							return 254
						} else {
							return 267
						}
					} else {
						if tzpolygon.Poly[1816].Contains(lat, lng) {
							return 243
						}
						if tzpolygon.Poly[1817].Contains(lat, lng) {
							return 267
						} else {
							return 254
						}
					}
				} else if lat < -0.156353 {
					if lng < 113.842086 {
						if tzpolygon.Poly[1818].Contains(lat, lng) {
							return 267
						} else {
							return 243
						}
					} else if lat < -2.785122 {
						if tzpolygon.Poly[1819].Contains(lat, lng) {
							return 243
						}
						if tzpolygon.Poly[1820].Contains(lat, lng) {
							return 267
						} else {
							return 258
						}
					} else {
						if tzpolygon.Poly[1821].Contains(lat, lng) {
							return 267
						} else {
							return 258
						}
					}
				} else if lng < 113.842086 {
					if lat < 2.251313 {
						if lng < 112.521039 {
							if tzpolygon.Poly[1822].Contains(lat, lng) {
								return 267
							} else {
								return 254
							}
						} else {
							if tzpolygon.Poly[1823].Contains(lat, lng) {
								return 254
							}
							if tzpolygon.Poly[1824].Contains(lat, lng) {
								return 258
							} else {
								return 267
							}
						}
					} else {
						return 254
					}
				} else if lat < 2.472417 {
					if lng < 115.163133 {
						if lat < 1.158032 {
							if lng < 114.502610 {
								if tzpolygon.Poly[1825].Contains(lat, lng) {
									return 258
								} else {
									return 267
								}
							} else {
								if tzpolygon.Poly[1826].Contains(lat, lng) {
									return 267
								}
								if tzpolygon.Poly[1827].Contains(lat, lng) {
									return 267
								} else {
									return 258
								}
							}
						} else if lng < 114.502610 {
							if tzpolygon.Poly[1828].Contains(lat, lng) {
								return 254
							}
							if tzpolygon.Poly[1829].Contains(lat, lng) {
								return 267
							} else {
								return 258
							}
						} else {
							if tzpolygon.Poly[1830].Contains(lat, lng) {
								return 254
							} else {
								return 258
							}
						}
					} else {
						if tzpolygon.Poly[1831].Contains(lat, lng) {
							return 254
						}
						if tzpolygon.Poly[1832].Contains(lat, lng) {
							return 267
						} else {
							return 258
						}
					}
				} else if lng < 115.163133 {
					if lat < 3.786801 {
						if tzpolygon.Poly[1833].Contains(lat, lng) {
							return 258
						}
						if tzpolygon.Poly[1834].Contains(lat, lng) {
							return 258
						} else {
							return 254
						}
					} else if lng < 114.502610 {
						if tzpolygon.Poly[1835].Contains(lat, lng) {
							return 227
						} else {
							return 254
						}
					} else {
						if tzpolygon.Poly[1836].Contains(lat, lng) {
							return 254
						}
						if tzpolygon.Poly[1837].Contains(lat, lng) {
							return 254
						} else {
							return 227
						}
					}
				} else if lat < 3.786801 {
					if tzpolygon.Poly[1838].Contains(lat, lng) {
						return 254
					}
					if tzpolygon.Poly[1839].Contains(lat, lng) {
						return 254
					} else {
						return 258
					}
				} else {
					if tzpolygon.Poly[1840].Contains(lat, lng) {
						return 227
					}
					if tzpolygon.Poly[1841].Contains(lat, lng) {
						return 258
					} else {
						return 254
					}
				}
			} else {
				return 254
			}
		} else if lat < 3.446428 {
			if lat < -3.881070 {
				if lng < 122.144833 {
					return 258
				} else {
					if tzpolygon.Poly[1842].Contains(lat, lng) {
						return 244
					}
					if tzpolygon.Poly[1843].Contains(lat, lng) {
						return 258
					} else {
						return 233
					}
				}
			} else {
				if tzpolygon.Poly[1844].Contains(lat, lng) {
					return 244
				} else {
					return 258
				}
			}
		} else if lng < 119.439088 {
			if lat < 5.115101 {
				if lng < 118.472828 {
					if tzpolygon.Poly[1845].Contains(lat, lng) {
						return 258
					} else {
						return 254
					}
				} else if lat < 4.122173 {
					return 254
				} else {
					if tzpolygon.Poly[1846].Contains(lat, lng) {
						return 254
					} else {
						return 259
					}
				}
			} else {
				if tzpolygon.Poly[1847].Contains(lat, lng) {
					return 259
				} else {
					return 254
				}
			}
		} else {
			if tzpolygon.Poly[1848].Contains(lat, lng) {
				return 259
			} else {
				return 258
			}
		}
	} else if lat < -10.852463 {
		return 309
	} else if lat < 3.446428 {
		if lng < 131.183524 {
			if tzpolygon.Poly[1849].Contains(lat, lng) {
				return 416
			} else {
				return 244
			}
		} else if lat < 2.014817 {
			return 244
		} else {
			return 416
		}
	} else {
		return 416
	}
}
