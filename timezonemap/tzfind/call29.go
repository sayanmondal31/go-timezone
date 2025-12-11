package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call29(lat, lng float64) int {
	if lat < 26.335228 {
		if lng < 89.060866 {
			if lat < 22.121441 {
				if lat < 21.923331 {
					if tzpolygon.Poly[1885].Contains(lat, lng) {
						return 232
					} else {
						return 251
					}
				} else {
					if tzpolygon.Poly[1886].Contains(lat, lng) {
						return 232
					} else {
						return 251
					}
				}
			} else if lng < 84.228394 {
				return 251
			} else if lng < 86.644630 {
				return 251
			} else if lat < 24.228335 {
				if lng < 87.852748 {
					return 251
				} else if lat < 23.174888 {
					if tzpolygon.Poly[1887].Contains(lat, lng) {
						return 232
					} else {
						return 251
					}
				} else {
					if tzpolygon.Poly[1888].Contains(lat, lng) {
						return 251
					} else {
						return 232
					}
				}
			} else if lng < 87.852748 {
				return 251
			} else if lat < 25.281781 {
				if tzpolygon.Poly[1889].Contains(lat, lng) {
					return 251
				} else {
					return 232
				}
			} else if lng < 88.456807 {
				if tzpolygon.Poly[1890].Contains(lat, lng) {
					return 232
				} else {
					return 251
				}
			} else if lat < 25.808505 {
				if tzpolygon.Poly[1891].Contains(lat, lng) {
					return 251
				} else {
					return 232
				}
			} else {
				if tzpolygon.Poly[1892].Contains(lat, lng) {
					return 251
				}
				if tzpolygon.Poly[1893].Contains(lat, lng) {
					return 251
				} else {
					return 232
				}
			}
		} else if lat < 15.129296 {
			return 292
		} else if lng < 89.139934 {
			if lat < 22.048888 {
				if lat < 21.738194 {
					if tzpolygon.Poly[1894].Contains(lat, lng) {
						return 251
					} else {
						return 232
					}
				} else {
					if tzpolygon.Poly[1895].Contains(lat, lng) {
						return 251
					} else {
						return 232
					}
				}
			} else if lat < 22.208629 {
				if tzpolygon.Poly[1896].Contains(lat, lng) {
					return 251
				} else {
					return 232
				}
			} else {
				if tzpolygon.Poly[1897].Contains(lat, lng) {
					return 251
				} else {
					return 232
				}
			}
		} else if lat < 21.008819 {
			if tzpolygon.Poly[1898].Contains(lat, lng) {
				return 232
			} else {
				return 292
			}
		} else if lng < 91.809154 {
			if lat < 23.864359 {
				if tzpolygon.Poly[1899].Contains(lat, lng) {
					return 251
				} else {
					return 232
				}
			} else if lng < 90.474544 {
				if lat < 25.099794 {
					return 232
				} else if lng < 89.807239 {
					if tzpolygon.Poly[1900].Contains(lat, lng) {
						return 251
					} else {
						return 232
					}
				} else {
					if tzpolygon.Poly[1901].Contains(lat, lng) {
						return 251
					} else {
						return 232
					}
				}
			} else {
				if tzpolygon.Poly[1902].Contains(lat, lng) {
					return 232
				} else {
					return 251
				}
			}
		} else if lat < 23.672023 {
			if lng < 93.143763 {
				if lat < 22.340421 {
					if lng < 92.476458 {
						if tzpolygon.Poly[1903].Contains(lat, lng) {
							return 292
						} else {
							return 232
						}
					} else {
						if tzpolygon.Poly[1904].Contains(lat, lng) {
							return 232
						}
						if tzpolygon.Poly[1905].Contains(lat, lng) {
							return 251
						} else {
							return 292
						}
					}
				} else {
					if tzpolygon.Poly[1906].Contains(lat, lng) {
						return 232
					}
					if tzpolygon.Poly[1907].Contains(lat, lng) {
						return 292
					}
					if tzpolygon.Poly[1908].Contains(lat, lng) {
						return 292
					} else {
						return 251
					}
				}
			} else {
				if tzpolygon.Poly[1909].Contains(lat, lng) {
					return 251
				}
				if tzpolygon.Poly[1910].Contains(lat, lng) {
					return 251
				}
				if tzpolygon.Poly[1911].Contains(lat, lng) {
					return 251
				}
				if tzpolygon.Poly[1912].Contains(lat, lng) {
					return 251
				} else {
					return 292
				}
			}
		} else if lng < 93.143763 {
			if tzpolygon.Poly[1913].Contains(lat, lng) {
				return 232
			}
			if tzpolygon.Poly[1914].Contains(lat, lng) {
				return 232
			}
			if tzpolygon.Poly[1915].Contains(lat, lng) {
				return 232
			}
			if tzpolygon.Poly[1916].Contains(lat, lng) {
				return 232
			} else {
				return 251
			}
		} else {
			if tzpolygon.Poly[1917].Contains(lat, lng) {
				return 292
			} else {
				return 251
			}
		}
	} else if lng < 88.703311 {
		if lng < 84.049616 {
			if tzpolygon.Poly[1918].Contains(lat, lng) {
				return 249
			} else {
				return 251
			}
		} else if lng < 86.376464 {
			if lng < 85.213040 {
				if tzpolygon.Poly[1919].Contains(lat, lng) {
					return 251
				} else {
					return 249
				}
			} else {
				if tzpolygon.Poly[1920].Contains(lat, lng) {
					return 251
				}
				if tzpolygon.Poly[1921].Contains(lat, lng) {
					return 276
				} else {
					return 249
				}
			}
		} else if lng < 87.539887 {
			if lat < 27.291236 {
				if tzpolygon.Poly[1922].Contains(lat, lng) {
					return 251
				} else {
					return 249
				}
			} else {
				if tzpolygon.Poly[1923].Contains(lat, lng) {
					return 276
				} else {
					return 249
				}
			}
		} else if lat < 27.291108 {
			if lng < 88.121599 {
				if tzpolygon.Poly[1924].Contains(lat, lng) {
					return 249
				} else {
					return 251
				}
			} else {
				if tzpolygon.Poly[1925].Contains(lat, lng) {
					return 232
				}
				if tzpolygon.Poly[1926].Contains(lat, lng) {
					return 249
				}
				if tzpolygon.Poly[1927].Contains(lat, lng) {
					return 249
				} else {
					return 251
				}
			}
		} else if lng < 88.121599 {
			if tzpolygon.Poly[1928].Contains(lat, lng) {
				return 251
			}
			if tzpolygon.Poly[1929].Contains(lat, lng) {
				return 251
			}
			if tzpolygon.Poly[1930].Contains(lat, lng) {
				return 276
			} else {
				return 249
			}
		} else {
			if tzpolygon.Poly[1931].Contains(lat, lng) {
				return 249
			}
			if tzpolygon.Poly[1932].Contains(lat, lng) {
				return 276
			}
			if tzpolygon.Poly[1933].Contains(lat, lng) {
				return 276
			} else {
				return 251
			}
		}
	} else if lat < 26.458975 {
		if lng < 88.746746 {
			if tzpolygon.Poly[1934].Contains(lat, lng) {
				return 232
			} else {
				return 251
			}
		} else {
			if tzpolygon.Poly[1935].Contains(lat, lng) {
				return 232
			} else {
				return 251
			}
		}
	} else if lng < 91.590842 {
		if lng < 90.147077 {
			if lat < 27.352981 {
				if tzpolygon.Poly[1936].Contains(lat, lng) {
					return 276
				}
				if tzpolygon.Poly[1937].Contains(lat, lng) {
					return 283
				} else {
					return 251
				}
			} else {
				if tzpolygon.Poly[1938].Contains(lat, lng) {
					return 251
				}
				if tzpolygon.Poly[1939].Contains(lat, lng) {
					return 283
				} else {
					return 276
				}
			}
		} else if lat < 27.352981 {
			if tzpolygon.Poly[1940].Contains(lat, lng) {
				return 283
			} else {
				return 251
			}
		} else {
			if tzpolygon.Poly[1941].Contains(lat, lng) {
				return 251
			}
			if tzpolygon.Poly[1942].Contains(lat, lng) {
				return 251
			}
			if tzpolygon.Poly[1943].Contains(lat, lng) {
				return 276
			}
			if tzpolygon.Poly[1944].Contains(lat, lng) {
				return 276
			} else {
				return 283
			}
		}
	} else if lng < 93.034608 {
		if lat < 27.352981 {
			if tzpolygon.Poly[1945].Contains(lat, lng) {
				return 283
			} else {
				return 251
			}
		} else if lng < 92.312725 {
			if tzpolygon.Poly[1946].Contains(lat, lng) {
				return 276
			}
			if tzpolygon.Poly[1947].Contains(lat, lng) {
				return 283
			}
			if tzpolygon.Poly[1948].Contains(lat, lng) {
				return 283
			}
			if tzpolygon.Poly[1949].Contains(lat, lng) {
				return 283
			} else {
				return 251
			}
		} else {
			if tzpolygon.Poly[1950].Contains(lat, lng) {
				return 276
			} else {
				return 251
			}
		}
	} else {
		return 251
	}
}
