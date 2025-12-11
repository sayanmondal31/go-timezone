package tzfind

import "gotimezone/timezonemap/tzpolygon"

func call14(lat, lng float64) int {
	if lat < 15.084000 {
		if lng < -0.723987 {
			if lat < 9.636901 {
				if lng < -4.045655 {
					if tzpolygon.Poly[958].Contains(lat, lng) {
						return 47
					} else {
						return 1
					}
				} else if lat < 7.088077 {
					if tzpolygon.Poly[959].Contains(lat, lng) {
						return 1
					} else {
						return 2
					}
				} else {
					if tzpolygon.Poly[960].Contains(lat, lng) {
						return 2
					}
					if tzpolygon.Poly[961].Contains(lat, lng) {
						return 47
					} else {
						return 1
					}
				}
			} else if lng < -4.045655 {
				if lat < 12.360451 {
					if lng < -5.706489 {
						if lat < 10.998676 {
							if lng < -6.536906 {
								if tzpolygon.Poly[962].Contains(lat, lng) {
									return 6
								} else {
									return 1
								}
							} else {
								if tzpolygon.Poly[963].Contains(lat, lng) {
									return 1
								} else {
									return 6
								}
							}
						} else {
							return 6
						}
					} else if lat < 10.998676 {
						if lng < -4.876072 {
							if lat < 10.317788 {
								if tzpolygon.Poly[964].Contains(lat, lng) {
									return 47
								}
								if tzpolygon.Poly[965].Contains(lat, lng) {
									return 47
								}
								if tzpolygon.Poly[966].Contains(lat, lng) {
									return 47
								} else {
									return 1
								}
							} else {
								if tzpolygon.Poly[967].Contains(lat, lng) {
									return 1
								}
								if tzpolygon.Poly[968].Contains(lat, lng) {
									return 1
								}
								if tzpolygon.Poly[969].Contains(lat, lng) {
									return 1
								}
								if tzpolygon.Poly[970].Contains(lat, lng) {
									return 6
								} else {
									return 47
								}
							}
						} else {
							if tzpolygon.Poly[971].Contains(lat, lng) {
								return 47
							} else {
								return 1
							}
						}
					} else {
						if tzpolygon.Poly[972].Contains(lat, lng) {
							return 47
						} else {
							return 6
						}
					}
				} else {
					if tzpolygon.Poly[973].Contains(lat, lng) {
						return 47
					} else {
						return 6
					}
				}
			} else if lat < 12.360451 {
				if lng < -2.384821 {
					if tzpolygon.Poly[974].Contains(lat, lng) {
						return 1
					}
					if tzpolygon.Poly[975].Contains(lat, lng) {
						return 2
					} else {
						return 47
					}
				} else {
					if tzpolygon.Poly[976].Contains(lat, lng) {
						return 47
					} else {
						return 2
					}
				}
			} else {
				if tzpolygon.Poly[977].Contains(lat, lng) {
					return 6
				} else {
					return 47
				}
			}
		} else if lng < 2.408972 {
			if lat < 11.895485 {
				if lat < 8.466663 {
					if lat < 6.752252 {
						if tzpolygon.Poly[978].Contains(lat, lng) {
							return 2
						}
						if tzpolygon.Poly[979].Contains(lat, lng) {
							return 48
						} else {
							return 33
						}
					} else if lng < 0.842492 {
						if tzpolygon.Poly[980].Contains(lat, lng) {
							return 33
						} else {
							return 2
						}
					} else {
						if tzpolygon.Poly[981].Contains(lat, lng) {
							return 48
						} else {
							return 33
						}
					}
				} else if lat < 10.181074 {
					if lng < 0.842492 {
						if lat < 9.323868 {
							if tzpolygon.Poly[982].Contains(lat, lng) {
								return 33
							} else {
								return 2
							}
						} else {
							if tzpolygon.Poly[983].Contains(lat, lng) {
								return 33
							} else {
								return 2
							}
						}
					} else {
						if tzpolygon.Poly[984].Contains(lat, lng) {
							return 48
						} else {
							return 33
						}
					}
				} else if lng < 0.842492 {
					if lat < 11.038280 {
						if lng < 0.059253 {
							if tzpolygon.Poly[985].Contains(lat, lng) {
								return 33
							}
							if tzpolygon.Poly[986].Contains(lat, lng) {
								return 47
							} else {
								return 2
							}
						} else {
							if tzpolygon.Poly[987].Contains(lat, lng) {
								return 2
							}
							if tzpolygon.Poly[988].Contains(lat, lng) {
								return 47
							}
							if tzpolygon.Poly[989].Contains(lat, lng) {
								return 48
							} else {
								return 33
							}
						}
					} else {
						if tzpolygon.Poly[990].Contains(lat, lng) {
							return 33
						}
						if tzpolygon.Poly[991].Contains(lat, lng) {
							return 47
						} else {
							return 2
						}
					}
				} else if lat < 11.038280 {
					if tzpolygon.Poly[992].Contains(lat, lng) {
						return 33
					}
					if tzpolygon.Poly[993].Contains(lat, lng) {
						return 33
					}
					if tzpolygon.Poly[994].Contains(lat, lng) {
						return 47
					}
					if tzpolygon.Poly[995].Contains(lat, lng) {
						return 47
					} else {
						return 48
					}
				} else {
					if tzpolygon.Poly[996].Contains(lat, lng) {
						return 48
					}
					if tzpolygon.Poly[997].Contains(lat, lng) {
						return 48
					} else {
						return 47
					}
				}
			} else if lat < 13.489743 {
				if tzpolygon.Poly[998].Contains(lat, lng) {
					return 47
				}
				if tzpolygon.Poly[999].Contains(lat, lng) {
					return 48
				}
				if tzpolygon.Poly[1000].Contains(lat, lng) {
					return 48
				} else {
					return 45
				}
			} else {
				if tzpolygon.Poly[1001].Contains(lat, lng) {
					return 6
				}
				if tzpolygon.Poly[1002].Contains(lat, lng) {
					return 47
				} else {
					return 45
				}
			}
		} else if lat < 9.576548 {
			if lat < 6.822822 {
				if tzpolygon.Poly[1003].Contains(lat, lng) {
					return 48
				} else {
					return 31
				}
			} else {
				if tzpolygon.Poly[1004].Contains(lat, lng) {
					return 48
				} else {
					return 31
				}
			}
		} else if lat < 12.330274 {
			if lng < 5.039725 {
				if lat < 10.953411 {
					if tzpolygon.Poly[1005].Contains(lat, lng) {
						return 48
					} else {
						return 31
					}
				} else if lng < 3.724348 {
					if tzpolygon.Poly[1006].Contains(lat, lng) {
						return 31
					}
					if tzpolygon.Poly[1007].Contains(lat, lng) {
						return 45
					}
					if tzpolygon.Poly[1008].Contains(lat, lng) {
						return 45
					}
					if tzpolygon.Poly[1009].Contains(lat, lng) {
						return 45
					} else {
						return 48
					}
				} else {
					if tzpolygon.Poly[1010].Contains(lat, lng) {
						return 48
					} else {
						return 31
					}
				}
			} else {
				return 31
			}
		} else {
			if tzpolygon.Poly[1011].Contains(lat, lng) {
				return 31
			}
			if tzpolygon.Poly[1012].Contains(lat, lng) {
				return 48
			} else {
				return 45
			}
		}
	} else if lng < 0.151578 {
		if tzpolygon.Poly[1013].Contains(lat, lng) {
			return 4
		}
		if tzpolygon.Poly[1014].Contains(lat, lng) {
			return 46
		} else {
			return 6
		}
	} else if lat < 21.258772 {
		if lng < 3.911028 {
			if lat < 18.171386 {
				if tzpolygon.Poly[1015].Contains(lat, lng) {
					return 45
				} else {
					return 6
				}
			} else if lng < 2.031303 {
				if tzpolygon.Poly[1016].Contains(lat, lng) {
					return 4
				} else {
					return 6
				}
			} else {
				if tzpolygon.Poly[1017].Contains(lat, lng) {
					return 4
				} else {
					return 6
				}
			}
		} else {
			if tzpolygon.Poly[1018].Contains(lat, lng) {
				return 4
			}
			if tzpolygon.Poly[1019].Contains(lat, lng) {
				return 6
			} else {
				return 45
			}
		}
	} else {
		if tzpolygon.Poly[1020].Contains(lat, lng) {
			return 6
		} else {
			return 4
		}
	}
}
