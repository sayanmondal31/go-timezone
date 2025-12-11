package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call30(lat, lng float64) int {
	if lat < 18.448556 {
		if lng < 102.253288 {
			if lat < 8.292758 {
				return 223
			} else if lat < 18.219182 {
				if lng < 102.082795 {
					if tzpolygon.Poly[1951].Contains(lat, lng) {
						return 289
					} else {
						return 223
					}
				} else {
					if tzpolygon.Poly[1952].Contains(lat, lng) {
						return 289
					} else {
						return 223
					}
				}
			} else {
				if tzpolygon.Poly[1953].Contains(lat, lng) {
					return 223
				} else {
					return 289
				}
			}
		} else if lng < 107.634999 {
			if lat < 15.319436 {
				if lat < 11.749251 {
					if lng < 104.944143 {
						if tzpolygon.Poly[1954].Contains(lat, lng) {
							return 223
						}
						if tzpolygon.Poly[1955].Contains(lat, lng) {
							return 239
						} else {
							return 266
						}
					} else if lat < 9.969693 {
						return 239
					} else if lng < 106.289571 {
						if lat < 10.859472 {
							if tzpolygon.Poly[1956].Contains(lat, lng) {
								return 266
							}
							if tzpolygon.Poly[1957].Contains(lat, lng) {
								return 266
							}
							if tzpolygon.Poly[1958].Contains(lat, lng) {
								return 266
							} else {
								return 239
							}
						} else {
							if tzpolygon.Poly[1959].Contains(lat, lng) {
								return 239
							}
							if tzpolygon.Poly[1960].Contains(lat, lng) {
								return 239
							}
							if tzpolygon.Poly[1961].Contains(lat, lng) {
								return 239
							} else {
								return 266
							}
						}
					} else {
						if tzpolygon.Poly[1962].Contains(lat, lng) {
							return 266
						} else {
							return 239
						}
					}
				} else if lng < 104.944143 {
					if lat < 13.534344 {
						if tzpolygon.Poly[1963].Contains(lat, lng) {
							return 266
						} else {
							return 223
						}
					} else if lng < 103.598716 {
						if tzpolygon.Poly[1964].Contains(lat, lng) {
							return 266
						} else {
							return 223
						}
					} else {
						if tzpolygon.Poly[1965].Contains(lat, lng) {
							return 266
						} else {
							return 223
						}
					}
				} else if lat < 13.534344 {
					if lng < 106.289571 {
						if tzpolygon.Poly[1966].Contains(lat, lng) {
							return 239
						}
						if tzpolygon.Poly[1967].Contains(lat, lng) {
							return 239
						} else {
							return 266
						}
					} else {
						if tzpolygon.Poly[1968].Contains(lat, lng) {
							return 266
						} else {
							return 239
						}
					}
				} else if lng < 106.289571 {
					if lat < 14.426890 {
						if lng < 105.616857 {
							if tzpolygon.Poly[1969].Contains(lat, lng) {
								return 266
							}
							if tzpolygon.Poly[1970].Contains(lat, lng) {
								return 289
							} else {
								return 223
							}
						} else {
							if tzpolygon.Poly[1971].Contains(lat, lng) {
								return 289
							} else {
								return 266
							}
						}
					} else {
						if tzpolygon.Poly[1972].Contains(lat, lng) {
							return 223
						}
						if tzpolygon.Poly[1973].Contains(lat, lng) {
							return 266
						} else {
							return 289
						}
					}
				} else if lat < 14.426890 {
					if tzpolygon.Poly[1974].Contains(lat, lng) {
						return 239
					}
					if tzpolygon.Poly[1975].Contains(lat, lng) {
						return 289
					}
					if tzpolygon.Poly[1976].Contains(lat, lng) {
						return 289
					} else {
						return 266
					}
				} else if lng < 106.962285 {
					if tzpolygon.Poly[1977].Contains(lat, lng) {
						return 266
					} else {
						return 289
					}
				} else {
					if tzpolygon.Poly[1978].Contains(lat, lng) {
						return 239
					}
					if tzpolygon.Poly[1979].Contains(lat, lng) {
						return 266
					}
					if tzpolygon.Poly[1980].Contains(lat, lng) {
						return 266
					} else {
						return 289
					}
				}
			} else if lng < 103.407830 {
				if tzpolygon.Poly[1981].Contains(lat, lng) {
					return 289
				} else {
					return 223
				}
			} else if lng < 105.521414 {
				if lat < 16.883996 {
					if tzpolygon.Poly[1982].Contains(lat, lng) {
						return 289
					}
					if tzpolygon.Poly[1983].Contains(lat, lng) {
						return 289
					} else {
						return 223
					}
				} else {
					if tzpolygon.Poly[1984].Contains(lat, lng) {
						return 223
					}
					if tzpolygon.Poly[1985].Contains(lat, lng) {
						return 239
					} else {
						return 289
					}
				}
			} else if lat < 16.883996 {
				if lng < 106.578207 {
					if tzpolygon.Poly[1986].Contains(lat, lng) {
						return 223
					}
					if tzpolygon.Poly[1987].Contains(lat, lng) {
						return 223
					}
					if tzpolygon.Poly[1988].Contains(lat, lng) {
						return 239
					} else {
						return 289
					}
				} else {
					if tzpolygon.Poly[1989].Contains(lat, lng) {
						return 289
					} else {
						return 239
					}
				}
			} else {
				if tzpolygon.Poly[1990].Contains(lat, lng) {
					return 289
				} else {
					return 239
				}
			}
		} else if lat < 17.561326 {
			return 239
		} else {
			return 276
		}
	} else if lng < 108.223287 {
		if lng < 101.357205 {
			if lat < 19.605225 {
				if lat < 19.049923 {
					if tzpolygon.Poly[1991].Contains(lat, lng) {
						return 223
					} else {
						return 289
					}
				} else {
					if tzpolygon.Poly[1992].Contains(lat, lng) {
						return 223
					} else {
						return 289
					}
				}
			} else if lat < 21.355555 {
				if tzpolygon.Poly[1993].Contains(lat, lng) {
					return 289
				} else {
					return 276
				}
			} else {
				if tzpolygon.Poly[1994].Contains(lat, lng) {
					return 289
				} else {
					return 276
				}
			}
		} else if lat < 23.347772 {
			if lng < 104.790246 {
				if lat < 20.898164 {
					if lng < 103.073725 {
						return 289
					} else if lat < 19.673360 {
						if tzpolygon.Poly[1995].Contains(lat, lng) {
							return 239
						} else {
							return 289
						}
					} else if lng < 103.931986 {
						if tzpolygon.Poly[1996].Contains(lat, lng) {
							return 239
						}
						if tzpolygon.Poly[1997].Contains(lat, lng) {
							return 239
						} else {
							return 289
						}
					} else {
						if tzpolygon.Poly[1998].Contains(lat, lng) {
							return 289
						} else {
							return 239
						}
					}
				} else if lng < 103.073725 {
					if lat < 22.122968 {
						if lng < 102.215465 {
							if tzpolygon.Poly[1999].Contains(lat, lng) {
								return 276
							} else {
								return 289
							}
						} else {
							if tzpolygon.Poly[2000].Contains(lat, lng) {
								return 239
							} else {
								return 289
							}
						}
					} else if lng < 102.215465 {
						if tzpolygon.Poly[2001].Contains(lat, lng) {
							return 239
						}
						if tzpolygon.Poly[2002].Contains(lat, lng) {
							return 289
						} else {
							return 276
						}
					} else {
						if tzpolygon.Poly[2003].Contains(lat, lng) {
							return 276
						}
						if tzpolygon.Poly[2004].Contains(lat, lng) {
							return 289
						} else {
							return 239
						}
					}
				} else if lat < 22.122968 {
					if tzpolygon.Poly[2005].Contains(lat, lng) {
						return 289
					}
					if tzpolygon.Poly[2006].Contains(lat, lng) {
						return 289
					}
					if tzpolygon.Poly[2007].Contains(lat, lng) {
						return 289
					} else {
						return 239
					}
				} else {
					if tzpolygon.Poly[2008].Contains(lat, lng) {
						return 276
					} else {
						return 239
					}
				}
			} else if lat < 20.898164 {
				if tzpolygon.Poly[2009].Contains(lat, lng) {
					return 289
				}
				if tzpolygon.Poly[2010].Contains(lat, lng) {
					return 289
				} else {
					return 239
				}
			} else if lng < 106.506766 {
				if tzpolygon.Poly[2011].Contains(lat, lng) {
					return 276
				}
				if tzpolygon.Poly[2012].Contains(lat, lng) {
					return 276
				} else {
					return 239
				}
			} else if lat < 22.122968 {
				if tzpolygon.Poly[2013].Contains(lat, lng) {
					return 276
				} else {
					return 239
				}
			} else {
				if tzpolygon.Poly[2014].Contains(lat, lng) {
					return 239
				} else {
					return 276
				}
			}
		} else {
			if tzpolygon.Poly[2015].Contains(lat, lng) {
				return 239
			} else {
				return 276
			}
		}
	} else {
		return 276
	}
}
