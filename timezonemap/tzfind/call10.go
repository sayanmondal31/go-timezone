package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call10(lat, lng float64) int {
	if lat < -9.893535 {
		if lng < -71.171189 {
			if tzpolygon.Poly[674].Contains(lat, lng) {
				return 175
			} else {
				return 133
			}
		} else if lng < -68.895567 {
			if lat < -11.792956 {
				if tzpolygon.Poly[675].Contains(lat, lng) {
					return 133
				} else {
					return 132
				}
			} else {
				if tzpolygon.Poly[676].Contains(lat, lng) {
					return 132
				}
				if tzpolygon.Poly[677].Contains(lat, lng) {
					return 133
				} else {
					return 175
				}
			}
		} else if lat < -11.792956 {
			if tzpolygon.Poly[678].Contains(lat, lng) {
				return 133
			} else {
				return 132
			}
		} else {
			if tzpolygon.Poly[679].Contains(lat, lng) {
				return 132
			} else {
				return 175
			}
		}
	} else if lat < -0.193865 {
		if lng < -67.558582 {
			if lat < -5.043700 {
				if lng < -71.174515 {
					if lat < -7.468617 {
						if lng < -72.982482 {
							if lat < -8.681076 {
								if tzpolygon.Poly[680].Contains(lat, lng) {
									return 175
								}
								if tzpolygon.Poly[681].Contains(lat, lng) {
									return 175
								} else {
									return 133
								}
							} else {
								if tzpolygon.Poly[682].Contains(lat, lng) {
									return 175
								} else {
									return 133
								}
							}
						} else {
							if tzpolygon.Poly[683].Contains(lat, lng) {
								return 101
							}
							if tzpolygon.Poly[684].Contains(lat, lng) {
								return 133
							}
							if tzpolygon.Poly[685].Contains(lat, lng) {
								return 133
							} else {
								return 175
							}
						}
					} else if lng < -72.982482 {
						if tzpolygon.Poly[686].Contains(lat, lng) {
							return 101
						}
						if tzpolygon.Poly[687].Contains(lat, lng) {
							return 175
						} else {
							return 133
						}
					} else {
						if tzpolygon.Poly[688].Contains(lat, lng) {
							return 133
						}
						if tzpolygon.Poly[689].Contains(lat, lng) {
							return 175
						} else {
							return 101
						}
					}
				} else {
					if tzpolygon.Poly[690].Contains(lat, lng) {
						return 101
					}
					if tzpolygon.Poly[691].Contains(lat, lng) {
						return 133
					}
					if tzpolygon.Poly[692].Contains(lat, lng) {
						return 138
					} else {
						return 175
					}
				}
			} else if lng < -71.174515 {
				if lat < -2.618782 {
					if lng < -72.982482 {
						return 133
					} else if lat < -3.831241 {
						if lng < -72.078499 {
							if tzpolygon.Poly[693].Contains(lat, lng) {
								return 101
							} else {
								return 133
							}
						} else {
							if tzpolygon.Poly[694].Contains(lat, lng) {
								return 133
							} else {
								return 101
							}
						}
					} else {
						return 133
					}
				} else if lng < -72.982482 {
					if lat < -1.406323 {
						if tzpolygon.Poly[695].Contains(lat, lng) {
							return 80
						} else {
							return 133
						}
					} else if lng < -73.886466 {
						if tzpolygon.Poly[696].Contains(lat, lng) {
							return 80
						} else {
							return 133
						}
					} else {
						if tzpolygon.Poly[697].Contains(lat, lng) {
							return 133
						} else {
							return 80
						}
					}
				} else if lat < -1.406323 {
					if lng < -72.078499 {
						if tzpolygon.Poly[698].Contains(lat, lng) {
							return 133
						} else {
							return 80
						}
					} else {
						if tzpolygon.Poly[699].Contains(lat, lng) {
							return 133
						} else {
							return 80
						}
					}
				} else {
					return 80
				}
			} else if lat < -2.618782 {
				if lng < -69.366549 {
					if lat < -3.831241 {
						if lng < -70.270532 {
							if lat < -4.437470 {
								return 101
							} else if lng < -70.722524 {
								if tzpolygon.Poly[700].Contains(lat, lng) {
									return 133
								} else {
									return 101
								}
							} else {
								if tzpolygon.Poly[701].Contains(lat, lng) {
									return 80
								}
								if tzpolygon.Poly[702].Contains(lat, lng) {
									return 80
								}
								if tzpolygon.Poly[703].Contains(lat, lng) {
									return 80
								}
								if tzpolygon.Poly[704].Contains(lat, lng) {
									return 101
								} else {
									return 133
								}
							}
						} else {
							if tzpolygon.Poly[705].Contains(lat, lng) {
								return 80
							}
							if tzpolygon.Poly[706].Contains(lat, lng) {
								return 101
							}
							if tzpolygon.Poly[707].Contains(lat, lng) {
								return 138
							} else {
								return 133
							}
						}
					} else {
						if tzpolygon.Poly[708].Contains(lat, lng) {
							return 80
						}
						if tzpolygon.Poly[709].Contains(lat, lng) {
							return 138
						} else {
							return 133
						}
					}
				} else {
					return 138
				}
			} else if lng < -69.366549 {
				if lat < -1.406323 {
					if tzpolygon.Poly[710].Contains(lat, lng) {
						return 133
					}
					if tzpolygon.Poly[711].Contains(lat, lng) {
						return 138
					} else {
						return 80
					}
				} else {
					if tzpolygon.Poly[712].Contains(lat, lng) {
						return 138
					} else {
						return 80
					}
				}
			} else {
				return 138
			}
		} else {
			if tzpolygon.Poly[713].Contains(lat, lng) {
				return 167
			}
			if tzpolygon.Poly[714].Contains(lat, lng) {
				return 175
			} else {
				return 138
			}
		}
	} else if lat < 4.205010 {
		if lng < -70.705196 {
			return 80
		} else if lat < 2.005573 {
			if lng < -68.662570 {
				if lat < 0.905854 {
					if tzpolygon.Poly[715].Contains(lat, lng) {
						return 80
					} else {
						return 138
					}
				} else {
					if tzpolygon.Poly[716].Contains(lat, lng) {
						return 138
					} else {
						return 80
					}
				}
			} else if lat < 0.905854 {
				return 138
			} else if lng < -67.641257 {
				if tzpolygon.Poly[717].Contains(lat, lng) {
					return 80
				}
				if tzpolygon.Poly[718].Contains(lat, lng) {
					return 80
				} else {
					return 138
				}
			} else {
				if tzpolygon.Poly[719].Contains(lat, lng) {
					return 85
				}
				if tzpolygon.Poly[720].Contains(lat, lng) {
					return 138
				} else {
					return 80
				}
			}
		} else if lng < -68.662570 {
			return 80
		} else if lat < 3.105291 {
			if tzpolygon.Poly[721].Contains(lat, lng) {
				return 85
			}
			if tzpolygon.Poly[722].Contains(lat, lng) {
				return 138
			}
			if tzpolygon.Poly[723].Contains(lat, lng) {
				return 138
			} else {
				return 80
			}
		} else {
			if tzpolygon.Poly[724].Contains(lat, lng) {
				return 85
			} else {
				return 80
			}
		}
	} else if lng < -70.705196 {
		if tzpolygon.Poly[725].Contains(lat, lng) {
			return 85
		} else {
			return 80
		}
	} else if lat < 6.404447 {
		if lng < -68.662570 {
			if tzpolygon.Poly[726].Contains(lat, lng) {
				return 85
			} else {
				return 80
			}
		} else {
			if tzpolygon.Poly[727].Contains(lat, lng) {
				return 80
			} else {
				return 85
			}
		}
	} else {
		if tzpolygon.Poly[728].Contains(lat, lng) {
			return 80
		} else {
			return 85
		}
	}
}
