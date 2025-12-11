package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call25(lat, lng float64) int {
	if lng < -15.623845 {
		if lng < -52.323198 {
			return call20(lat, lng)
		} else if lat < 38.109494 {
			if lat < 29.059666 {
				return 297
			} else if lng < -24.531025 {
				return 295
			} else {
				return 300
			}
		} else if lat < 39.926735 {
			return 295
		} else if lat < 67.353000 {
			if lng < -32.286453 {
				return 106
			} else {
				return 301
			}
		} else if lat < 72.400000 {
			if tzpolygon.Poly[1659].Contains(lat, lng) {
				return 180
			} else {
				return 106
			}
		} else {
			if tzpolygon.Poly[1660].Contains(lat, lng) {
				return 94
			} else {
				return 106
			}
		}
	} else if lat < 43.993309 {
		if lat < 36.155038 {
			if lat < 35.320152 {
				if lng < -15.127390 {
					return 297
				} else if lng < -4.897429 {
					if lng < -9.816326 {
						if tzpolygon.Poly[1661].Contains(lat, lng) {
							return 21
						}
						if tzpolygon.Poly[1662].Contains(lat, lng) {
							return 297
						} else {
							return 14
						}
					} else {
						if tzpolygon.Poly[1663].Contains(lat, lng) {
							return 4
						}
						if tzpolygon.Poly[1664].Contains(lat, lng) {
							return 21
						} else {
							return 14
						}
					}
				} else if lng < 0.021467 {
					if lat < 31.376848 {
						if tzpolygon.Poly[1665].Contains(lat, lng) {
							return 14
						} else {
							return 4
						}
					} else if lng < -2.437981 {
						if tzpolygon.Poly[1666].Contains(lat, lng) {
							return 4
						}
						if tzpolygon.Poly[1667].Contains(lat, lng) {
							return 15
						} else {
							return 14
						}
					} else {
						if tzpolygon.Poly[1668].Contains(lat, lng) {
							return 14
						} else {
							return 4
						}
					}
				} else {
					return 4
				}
			} else if lng < -5.048803 {
				if lat < 35.917950 {
					if tzpolygon.Poly[1669].Contains(lat, lng) {
						return 14
					} else {
						return 15
					}
				} else if lat < 36.050527 {
					if tzpolygon.Poly[1670].Contains(lat, lng) {
						return 345
					} else {
						return 14
					}
				} else {
					if tzpolygon.Poly[1671].Contains(lat, lng) {
						return 345
					} else {
						return 332
					}
				}
			} else if lng < -2.811975 {
				if tzpolygon.Poly[1672].Contains(lat, lng) {
					return 14
				} else {
					return 345
				}
			} else {
				if tzpolygon.Poly[1673].Contains(lat, lng) {
					return 14
				} else {
					return 4
				}
			}
		} else if lat < 42.154311 {
			if lng < -6.189159 {
				if lat < 41.574832 {
					if lat < 38.864935 {
						if tzpolygon.Poly[1674].Contains(lat, lng) {
							return 345
						} else {
							return 341
						}
					} else if lng < -8.003728 {
						return 341
					} else if lat < 40.219884 {
						if tzpolygon.Poly[1675].Contains(lat, lng) {
							return 345
						} else {
							return 341
						}
					} else {
						if tzpolygon.Poly[1676].Contains(lat, lng) {
							return 345
						} else {
							return 341
						}
					}
				} else if lng < -7.685539 {
					if tzpolygon.Poly[1677].Contains(lat, lng) {
						return 345
					}
					if tzpolygon.Poly[1678].Contains(lat, lng) {
						return 345
					} else {
						return 341
					}
				} else {
					if tzpolygon.Poly[1679].Contains(lat, lng) {
						return 341
					} else {
						return 345
					}
				}
			} else if lat < 37.126460 {
				if lng < -0.881233 {
					return 4
				} else {
					return 345
				}
			} else {
				return 345
			}
		} else if lng < -2.317545 {
			return 345
		} else if lng < 1.311409 {
			if lng < -0.503068 {
				if tzpolygon.Poly[1680].Contains(lat, lng) {
					return 352
				} else {
					return 345
				}
			} else {
				if tzpolygon.Poly[1681].Contains(lat, lng) {
					return 352
				} else {
					return 345
				}
			}
		} else if lng < 3.125887 {
			if lat < 43.073810 {
				if lng < 2.218648 {
					if tzpolygon.Poly[1682].Contains(lat, lng) {
						return 319
					}
					if tzpolygon.Poly[1683].Contains(lat, lng) {
						return 352
					} else {
						return 345
					}
				} else {
					if tzpolygon.Poly[1684].Contains(lat, lng) {
						return 352
					} else {
						return 345
					}
				}
			} else {
				return 352
			}
		} else {
			if tzpolygon.Poly[1685].Contains(lat, lng) {
				return 345
			} else {
				return 352
			}
		}
	} else if lat < 55.636000 {
		if lng < 2.091912 {
			if lng < -5.658236 {
				if lat < 50.399839 {
					return 343
				} else if lat < 51.934425 {
					if lng < -6.501750 {
						return 331
					} else {
						return 343
					}
				} else if lng < -8.335807 {
					return 331
				} else if lat < 53.785212 {
					return 331
				} else if lng < -6.997022 {
					if lat < 54.710606 {
						if tzpolygon.Poly[1686].Contains(lat, lng) {
							return 343
						} else {
							return 331
						}
					} else {
						if tzpolygon.Poly[1687].Contains(lat, lng) {
							return 343
						}
						if tzpolygon.Poly[1688].Contains(lat, lng) {
							return 343
						} else {
							return 331
						}
					}
				} else {
					if tzpolygon.Poly[1689].Contains(lat, lng) {
						return 343
					} else {
						return 331
					}
				}
			} else if lat < 51.227462 {
				if lng < -1.783162 {
					if lat < 48.663863 {
						return 352
					} else {
						if tzpolygon.Poly[1690].Contains(lat, lng) {
							return 333
						}
						if tzpolygon.Poly[1691].Contains(lat, lng) {
							return 337
						}
						if tzpolygon.Poly[1692].Contains(lat, lng) {
							return 352
						} else {
							return 343
						}
					}
				} else {
					if tzpolygon.Poly[1693].Contains(lat, lng) {
						return 343
					} else {
						return 352
					}
				}
			} else {
				if tzpolygon.Poly[1694].Contains(lat, lng) {
					return 335
				} else {
					return 343
				}
			}
		} else if lat < 48.742113 {
			return 352
		} else if lat < 51.116515 {
			if lng < 3.516138 {
				if tzpolygon.Poly[1695].Contains(lat, lng) {
					return 325
				}
				if tzpolygon.Poly[1696].Contains(lat, lng) {
					return 325
				} else {
					return 352
				}
			} else {
				if tzpolygon.Poly[1697].Contains(lat, lng) {
					return 352
				}
				if tzpolygon.Poly[1698].Contains(lat, lng) {
					return 352
				} else {
					return 325
				}
			}
		} else {
			if tzpolygon.Poly[1699].Contains(lat, lng) {
				return 325
			}
			if tzpolygon.Poly[1700].Contains(lat, lng) {
				return 325
			}
			if tzpolygon.Poly[1701].Contains(lat, lng) {
				return 352
			} else {
				return 318
			}
		}
	} else if lng < -10.028876 {
		if lat < 66.697330 {
			if lat < 60.822138 {
				return 301
			} else {
				return 343
			}
		} else {
			return 106
		}
	} else if lng < -5.419671 {
		if lat < 59.335000 {
			return 343
		} else if lat < 66.536849 {
			return 211
		} else {
			return 299
		}
	} else if lng < -0.320965 {
		return 343
	} else {
		return 351
	}
}
