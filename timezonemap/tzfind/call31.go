package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call31(lat, lng float64) int {
	if lat < 6.726082 {
		if lng < 100.205056 {
			if lng < 100.004163 {
				if tzpolygon.Poly[2016].Contains(lat, lng) {
					return 253
				} else {
					return 223
				}
			} else {
				if tzpolygon.Poly[2017].Contains(lat, lng) {
					return 253
				} else {
					return 223
				}
			}
		} else if lng < 100.624518 {
			if tzpolygon.Poly[2018].Contains(lat, lng) {
				return 253
			} else {
				return 223
			}
		} else {
			if tzpolygon.Poly[2019].Contains(lat, lng) {
				return 253
			} else {
				return 223
			}
		}
	} else if lng < 97.395561 {
		if lat < 12.069914 {
			return 292
		} else if lat < 18.599493 {
			if tzpolygon.Poly[2020].Contains(lat, lng) {
				return 223
			} else {
				return 292
			}
		} else if lat < 23.423240 {
			return 292
		} else if lat < 25.835113 {
			if tzpolygon.Poly[2021].Contains(lat, lng) {
				return 251
			} else {
				return 292
			}
		} else if lng < 95.936967 {
			if tzpolygon.Poly[2022].Contains(lat, lng) {
				return 292
			} else {
				return 251
			}
		} else if lat < 27.041050 {
			return 292
		} else if lng < 96.666264 {
			if tzpolygon.Poly[2023].Contains(lat, lng) {
				return 292
			} else {
				return 251
			}
		} else {
			if tzpolygon.Poly[2024].Contains(lat, lng) {
				return 276
			}
			if tzpolygon.Poly[2025].Contains(lat, lng) {
				return 292
			} else {
				return 251
			}
		}
	} else if lng < 101.170080 {
		if lat < 18.314450 {
			if lng < 99.664904 {
				if lat < 11.823147 {
					if tzpolygon.Poly[2026].Contains(lat, lng) {
						return 292
					} else {
						return 223
					}
				} else if lng < 97.548732 {
					if lat < 15.337759 {
						return 292
					} else {
						if tzpolygon.Poly[2027].Contains(lat, lng) {
							return 223
						} else {
							return 292
						}
					}
				} else if lat < 15.068799 {
					if lat < 13.445973 {
						if tzpolygon.Poly[2028].Contains(lat, lng) {
							return 223
						} else {
							return 292
						}
					} else {
						if tzpolygon.Poly[2029].Contains(lat, lng) {
							return 223
						} else {
							return 292
						}
					}
				} else if lat < 16.691624 {
					if lng < 98.606818 {
						if tzpolygon.Poly[2030].Contains(lat, lng) {
							return 223
						}
						if tzpolygon.Poly[2031].Contains(lat, lng) {
							return 223
						}
						if tzpolygon.Poly[2032].Contains(lat, lng) {
							return 223
						} else {
							return 292
						}
					} else {
						if tzpolygon.Poly[2033].Contains(lat, lng) {
							return 292
						}
						if tzpolygon.Poly[2034].Contains(lat, lng) {
							return 292
						} else {
							return 223
						}
					}
				} else if lng < 98.606818 {
					if lat < 17.503037 {
						if tzpolygon.Poly[2035].Contains(lat, lng) {
							return 223
						} else {
							return 292
						}
					} else {
						if tzpolygon.Poly[2036].Contains(lat, lng) {
							return 292
						} else {
							return 223
						}
					}
				} else {
					return 223
				}
			} else if lat < 10.556464 {
				return 223
			} else if lat < 18.050637 {
				if tzpolygon.Poly[2037].Contains(lat, lng) {
					return 289
				} else {
					return 223
				}
			} else if lat < 18.149411 {
				if tzpolygon.Poly[2038].Contains(lat, lng) {
					return 289
				} else {
					return 223
				}
			} else {
				if tzpolygon.Poly[2039].Contains(lat, lng) {
					return 289
				} else {
					return 223
				}
			}
		} else if lat < 18.554059 {
			if lng < 97.622409 {
				if lat < 18.487057 {
					if lng < 97.461327 {
						if tzpolygon.Poly[2040].Contains(lat, lng) {
							return 292
						} else {
							return 223
						}
					} else {
						if tzpolygon.Poly[2041].Contains(lat, lng) {
							return 292
						} else {
							return 223
						}
					}
				} else {
					if tzpolygon.Poly[2042].Contains(lat, lng) {
						return 292
					} else {
						return 223
					}
				}
			} else {
				if tzpolygon.Poly[2043].Contains(lat, lng) {
					return 289
				} else {
					return 223
				}
			}
		} else if lng < 97.410440 {
			if tzpolygon.Poly[2044].Contains(lat, lng) {
				return 223
			} else {
				return 292
			}
		} else if lat < 23.400523 {
			if lat < 20.977291 {
				if lng < 99.290260 {
					if lat < 19.765675 {
						if tzpolygon.Poly[2045].Contains(lat, lng) {
							return 292
						}
						if tzpolygon.Poly[2046].Contains(lat, lng) {
							return 292
						}
						if tzpolygon.Poly[2047].Contains(lat, lng) {
							return 292
						}
						if tzpolygon.Poly[2048].Contains(lat, lng) {
							return 292
						} else {
							return 223
						}
					} else {
						if tzpolygon.Poly[2049].Contains(lat, lng) {
							return 223
						}
						if tzpolygon.Poly[2050].Contains(lat, lng) {
							return 223
						}
						if tzpolygon.Poly[2051].Contains(lat, lng) {
							return 223
						}
						if tzpolygon.Poly[2052].Contains(lat, lng) {
							return 223
						} else {
							return 292
						}
					}
				} else if lat < 19.765675 {
					if tzpolygon.Poly[2053].Contains(lat, lng) {
						return 289
					} else {
						return 223
					}
				} else if lng < 100.230170 {
					if tzpolygon.Poly[2054].Contains(lat, lng) {
						return 289
					}
					if tzpolygon.Poly[2055].Contains(lat, lng) {
						return 292
					} else {
						return 223
					}
				} else {
					if tzpolygon.Poly[2056].Contains(lat, lng) {
						return 223
					}
					if tzpolygon.Poly[2057].Contains(lat, lng) {
						return 292
					} else {
						return 289
					}
				}
			} else if lng < 99.290260 {
				if tzpolygon.Poly[2058].Contains(lat, lng) {
					return 276
				}
				if tzpolygon.Poly[2059].Contains(lat, lng) {
					return 276
				} else {
					return 292
				}
			} else if lat < 22.188907 {
				if lng < 100.230170 {
					if tzpolygon.Poly[2060].Contains(lat, lng) {
						return 276
					} else {
						return 292
					}
				} else {
					if tzpolygon.Poly[2061].Contains(lat, lng) {
						return 276
					}
					if tzpolygon.Poly[2062].Contains(lat, lng) {
						return 276
					}
					if tzpolygon.Poly[2063].Contains(lat, lng) {
						return 289
					} else {
						return 292
					}
				}
			} else {
				if tzpolygon.Poly[2064].Contains(lat, lng) {
					return 292
				} else {
					return 276
				}
			}
		} else if lat < 25.823755 {
			if lng < 99.290260 {
				if lat < 24.612139 {
					if lng < 98.350350 {
						if tzpolygon.Poly[2065].Contains(lat, lng) {
							return 276
						} else {
							return 292
						}
					} else {
						if tzpolygon.Poly[2066].Contains(lat, lng) {
							return 292
						} else {
							return 276
						}
					}
				} else {
					if tzpolygon.Poly[2067].Contains(lat, lng) {
						return 292
					}
					if tzpolygon.Poly[2068].Contains(lat, lng) {
						return 292
					} else {
						return 276
					}
				}
			} else {
				return 276
			}
		} else if lng < 99.290260 {
			if lat < 27.035371 {
				if tzpolygon.Poly[2069].Contains(lat, lng) {
					return 292
				} else {
					return 276
				}
			} else {
				if tzpolygon.Poly[2070].Contains(lat, lng) {
					return 292
				} else {
					return 276
				}
			}
		} else {
			return 276
		}
	} else {
		return call30(lat, lng)
	}
}
