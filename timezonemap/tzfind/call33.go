package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call33(lat, lng float64) int {
	if lat < 38.285000 {
		if lat < 34.044171 {
			if lng < 60.483127 {
				return 282
			} else if lng < 65.220176 {
				if lat < 31.145579 {
					if lng < 62.851652 {
						if tzpolygon.Poly[2135].Contains(lat, lng) {
							return 246
						}
						if tzpolygon.Poly[2136].Contains(lat, lng) {
							return 248
						} else {
							return 282
						}
					} else {
						if tzpolygon.Poly[2137].Contains(lat, lng) {
							return 248
						} else {
							return 246
						}
					}
				} else {
					if tzpolygon.Poly[2138].Contains(lat, lng) {
						return 282
					} else {
						return 246
					}
				}
			} else if lat < 31.145579 {
				if tzpolygon.Poly[2139].Contains(lat, lng) {
					return 246
				} else {
					return 248
				}
			} else if lng < 67.588701 {
				if tzpolygon.Poly[2140].Contains(lat, lng) {
					return 248
				}
				if tzpolygon.Poly[2141].Contains(lat, lng) {
					return 248
				} else {
					return 246
				}
			} else if lat < 32.594875 {
				if tzpolygon.Poly[2142].Contains(lat, lng) {
					return 246
				}
				if tzpolygon.Poly[2143].Contains(lat, lng) {
					return 246
				} else {
					return 248
				}
			} else {
				if tzpolygon.Poly[2144].Contains(lat, lng) {
					return 248
				}
				if tzpolygon.Poly[2145].Contains(lat, lng) {
					return 248
				} else {
					return 246
				}
			}
		} else if lng < 56.756389 {
			if tzpolygon.Poly[2146].Contains(lat, lng) {
				return 218
			} else {
				return 282
			}
		} else if lng < 63.356807 {
			if lng < 60.056598 {
				if tzpolygon.Poly[2147].Contains(lat, lng) {
					return 218
				} else {
					return 282
				}
			} else if lat < 36.164585 {
				if lng < 61.706702 {
					if lat < 35.104378 {
						if tzpolygon.Poly[2148].Contains(lat, lng) {
							return 282
						} else {
							return 246
						}
					} else {
						if tzpolygon.Poly[2149].Contains(lat, lng) {
							return 218
						}
						if tzpolygon.Poly[2150].Contains(lat, lng) {
							return 246
						} else {
							return 282
						}
					}
				} else {
					if tzpolygon.Poly[2151].Contains(lat, lng) {
						return 246
					} else {
						return 218
					}
				}
			} else {
				if tzpolygon.Poly[2152].Contains(lat, lng) {
					return 282
				} else {
					return 218
				}
			}
		} else if lng < 66.657016 {
			if lat < 36.164585 {
				if tzpolygon.Poly[2153].Contains(lat, lng) {
					return 218
				} else {
					return 246
				}
			} else if lng < 65.006912 {
				if tzpolygon.Poly[2154].Contains(lat, lng) {
					return 246
				} else {
					return 218
				}
			} else {
				if tzpolygon.Poly[2155].Contains(lat, lng) {
					return 246
				}
				if tzpolygon.Poly[2156].Contains(lat, lng) {
					return 273
				}
				if tzpolygon.Poly[2157].Contains(lat, lng) {
					return 273
				} else {
					return 218
				}
			}
		} else if lat < 36.164585 {
			return 246
		} else if lng < 68.307120 {
			if lat < 37.224793 {
				if tzpolygon.Poly[2158].Contains(lat, lng) {
					return 235
				}
				if tzpolygon.Poly[2159].Contains(lat, lng) {
					return 273
				}
				if tzpolygon.Poly[2160].Contains(lat, lng) {
					return 273
				}
				if tzpolygon.Poly[2161].Contains(lat, lng) {
					return 273
				} else {
					return 246
				}
			} else {
				if tzpolygon.Poly[2162].Contains(lat, lng) {
					return 218
				}
				if tzpolygon.Poly[2163].Contains(lat, lng) {
					return 235
				}
				if tzpolygon.Poly[2164].Contains(lat, lng) {
					return 235
				}
				if tzpolygon.Poly[2165].Contains(lat, lng) {
					return 246
				}
				if tzpolygon.Poly[2166].Contains(lat, lng) {
					return 246
				}
				if tzpolygon.Poly[2167].Contains(lat, lng) {
					return 246
				} else {
					return 273
				}
			}
		} else {
			if tzpolygon.Poly[2168].Contains(lat, lng) {
				return 246
			}
			if tzpolygon.Poly[2169].Contains(lat, lng) {
				return 273
			} else {
				return 235
			}
		}
	} else if lng < 65.572439 {
		if lng < 62.755236 {
			if lng < 56.882133 {
				if tzpolygon.Poly[2170].Contains(lat, lng) {
					return 216
				}
				if tzpolygon.Poly[2171].Contains(lat, lng) {
					return 273
				} else {
					return 218
				}
			} else if lng < 59.818685 {
				if lat < 40.935715 {
					return 218
				} else if lng < 58.350409 {
					if tzpolygon.Poly[2172].Contains(lat, lng) {
						return 273
					} else {
						return 218
					}
				} else {
					if tzpolygon.Poly[2173].Contains(lat, lng) {
						return 273
					}
					if tzpolygon.Poly[2174].Contains(lat, lng) {
						return 273
					} else {
						return 218
					}
				}
			} else if lat < 40.935715 {
				if tzpolygon.Poly[2175].Contains(lat, lng) {
					return 273
				} else {
					return 218
				}
			} else {
				if tzpolygon.Poly[2176].Contains(lat, lng) {
					return 218
				}
				if tzpolygon.Poly[2177].Contains(lat, lng) {
					return 271
				} else {
					return 273
				}
			}
		} else if lat < 39.806350 {
			if tzpolygon.Poly[2178].Contains(lat, lng) {
				return 273
			} else {
				return 218
			}
		} else if lng < 64.572848 {
			if tzpolygon.Poly[2179].Contains(lat, lng) {
				return 271
			} else {
				return 273
			}
		} else {
			if tzpolygon.Poly[2180].Contains(lat, lng) {
				return 271
			} else {
				return 273
			}
		}
	} else if lat < 41.733579 {
		if lng < 67.764832 {
			if lat < 40.009289 {
				if tzpolygon.Poly[2181].Contains(lat, lng) {
					return 235
				}
				if tzpolygon.Poly[2182].Contains(lat, lng) {
					return 280
				} else {
					return 273
				}
			} else {
				if tzpolygon.Poly[2183].Contains(lat, lng) {
					return 213
				}
				if tzpolygon.Poly[2184].Contains(lat, lng) {
					return 273
				} else {
					return 280
				}
			}
		} else if lat < 40.009289 {
			if lng < 68.861028 {
				if lat < 39.147145 {
					if tzpolygon.Poly[2185].Contains(lat, lng) {
						return 235
					} else {
						return 273
					}
				} else {
					if tzpolygon.Poly[2186].Contains(lat, lng) {
						return 235
					} else {
						return 280
					}
				}
			} else {
				if tzpolygon.Poly[2187].Contains(lat, lng) {
					return 226
				}
				if tzpolygon.Poly[2188].Contains(lat, lng) {
					return 280
				} else {
					return 235
				}
			}
		} else if lng < 68.861028 {
			if lat < 40.871434 {
				if tzpolygon.Poly[2189].Contains(lat, lng) {
					return 213
				}
				if tzpolygon.Poly[2190].Contains(lat, lng) {
					return 235
				}
				if tzpolygon.Poly[2191].Contains(lat, lng) {
					return 235
				} else {
					return 280
				}
			} else {
				if tzpolygon.Poly[2192].Contains(lat, lng) {
					return 280
				}
				if tzpolygon.Poly[2193].Contains(lat, lng) {
					return 280
				} else {
					return 213
				}
			}
		} else if lat < 40.871434 {
			if lng < 69.409127 {
				if tzpolygon.Poly[2194].Contains(lat, lng) {
					return 226
				}
				if tzpolygon.Poly[2195].Contains(lat, lng) {
					return 280
				}
				if tzpolygon.Poly[2196].Contains(lat, lng) {
					return 280
				}
				if tzpolygon.Poly[2197].Contains(lat, lng) {
					return 280
				} else {
					return 235
				}
			} else {
				if tzpolygon.Poly[2198].Contains(lat, lng) {
					return 226
				}
				if tzpolygon.Poly[2199].Contains(lat, lng) {
					return 280
				} else {
					return 235
				}
			}
		} else {
			if tzpolygon.Poly[2200].Contains(lat, lng) {
				return 213
			} else {
				return 280
			}
		}
	} else {
		if tzpolygon.Poly[2201].Contains(lat, lng) {
			return 271
		}
		if tzpolygon.Poly[2202].Contains(lat, lng) {
			return 273
		} else {
			return 213
		}
	}
}
