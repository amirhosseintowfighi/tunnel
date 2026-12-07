// rea decompile_all
// name: main.(*Router).Snapshot
// address: 0x6dc320
// body: available
// range: 0x6dc320-0x6dd556 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___Router__Snapshot(main_Router *r,map_string_interface___ ~r0)

{
  int iVar1;
  int iVar2;
  undefined8 uVar3;
  main_flowQueue *pmVar4;
  internal_abi_ITab *piVar5;
  __uint8 val;
  internal_runtime_maps_Map *~r0_00;
  internal_runtime_maps_Map *extraout_RAX;
  undefined8 *extraout_RAX_00;
  undefined8 *extraout_RAX_01;
  map_string_interface___ extraout_RAX_02;
  undefined8 extraout_RAX_03;
  undefined8 *extraout_RAX_04;
  undefined8 *extraout_RAX_05;
  undefined8 *extraout_RAX_06;
  undefined8 *extraout_RAX_07;
  undefined8 extraout_RAX_08;
  undefined8 *extraout_RAX_09;
  undefined8 *extraout_RAX_10;
  undefined8 *extraout_RAX_11;
  undefined8 *extraout_RAX_12;
  undefined8 extraout_RAX_13;
  undefined8 *extraout_RAX_14;
  undefined8 *extraout_RAX_15;
  void *x;
  undefined8 extraout_RAX_16;
  undefined8 *extraout_RAX_17;
  undefined8 *extraout_RAX_18;
  undefined8 *extraout_RAX_19;
  undefined8 *extraout_RAX_20;
  undefined8 *extraout_RAX_21;
  undefined8 *extraout_RAX_22;
  undefined8 extraout_RAX_23;
  undefined8 *extraout_RAX_24;
  undefined8 *extraout_RAX_25;
  undefined8 extraout_RAX_26;
  undefined8 *extraout_RAX_27;
  undefined8 *extraout_RAX_28;
  undefined8 extraout_RAX_29;
  undefined8 *extraout_RAX_30;
  undefined8 *extraout_RAX_31;
  undefined8 extraout_RAX_32;
  undefined8 *extraout_RAX_33;
  undefined8 *extraout_RAX_34;
  uintptr extraout_RAX_35;
  internal_runtime_maps_Map *extraout_RAX_36;
  internal_runtime_maps_Map *extraout_RAX_37;
  internal_runtime_maps_Map *extraout_RAX_38;
  undefined8 extraout_RAX_39;
  undefined8 *extraout_RAX_40;
  undefined8 *extraout_RAX_41;
  undefined8 extraout_RAX_42;
  undefined8 *extraout_RAX_43;
  undefined8 *extraout_RAX_44;
  undefined8 extraout_RAX_45;
  undefined8 *extraout_RAX_46;
  undefined8 *extraout_RAX_47;
  undefined8 extraout_RAX_48;
  undefined8 *extraout_RAX_49;
  undefined8 *extraout_RAX_50;
  undefined8 *extraout_RAX_51;
  undefined8 *extraout_RAX_52;
  undefined8 extraout_RAX_53;
  undefined8 *extraout_RAX_54;
  undefined8 *extraout_RAX_55;
  undefined8 extraout_RAX_56;
  undefined8 *extraout_RAX_57;
  undefined8 *extraout_RAX_58;
  undefined8 *extraout_RAX_59;
  undefined8 *extraout_RAX_60;
  undefined8 extraout_RAX_61;
  undefined8 *extraout_RAX_62;
  undefined8 *extraout_RAX_63;
  undefined8 extraout_RAX_64;
  undefined8 *extraout_RAX_65;
  undefined8 *extraout_RAX_66;
  undefined8 extraout_RAX_67;
  undefined8 *extraout_RAX_68;
  undefined8 *extraout_RAX_69;
  undefined8 extraout_RAX_70;
  undefined8 *extraout_RAX_71;
  undefined8 *extraout_RAX_72;
  undefined8 extraout_RAX_73;
  undefined8 *extraout_RAX_74;
  undefined8 *extraout_RAX_75;
  undefined8 extraout_RAX_76;
  undefined8 *extraout_RAX_77;
  undefined8 *extraout_RAX_78;
  undefined8 extraout_RAX_79;
  undefined8 *extraout_RAX_80;
  undefined8 *extraout_RAX_81;
  uintptr extraout_RAX_82;
  internal_runtime_maps_Map *extraout_RAX_83;
  internal_runtime_maps_Map *extraout_RAX_84;
  internal_runtime_maps_Map *piVar6;
  internal_runtime_maps_Map *m;
  uint64 *extraout_RAX_85;
  undefined8 *extraout_RAX_86;
  undefined8 *extraout_RAX_87;
  undefined8 *extraout_RAX_88;
  void *pvVar7;
  undefined8 extraout_RAX_89;
  undefined8 *extraout_RAX_90;
  undefined8 *extraout_RAX_91;
  void *~r0_01;
  undefined8 extraout_RCX;
  undefined8 extraout_RCX_00;
  undefined8 extraout_RCX_01;
  undefined8 extraout_RCX_02;
  internal_abi_Type *piVar8;
  internal_abi_Type *extraout_RCX_03;
  undefined8 extraout_RCX_04;
  undefined8 extraout_RCX_05;
  uintptr extraout_RCX_06;
  undefined8 extraout_RCX_07;
  undefined8 extraout_RCX_08;
  undefined8 extraout_RCX_09;
  undefined8 extraout_RCX_10;
  undefined *~r0_02;
  undefined *extraout_RCX_11;
  undefined8 extraout_RCX_12;
  undefined8 extraout_RCX_13;
  undefined8 extraout_RCX_14;
  internal_abi_Type *extraout_RCX_15;
  internal_abi_Type *extraout_RCX_16;
  internal_abi_Type *extraout_RCX_17;
  internal_abi_Type *extraout_RCX_18;
  undefined8 extraout_RCX_19;
  uintptr extraout_RCX_20;
  undefined8 extraout_RCX_21;
  undefined8 extraout_RCX_22;
  uint uVar9;
  void *extraout_RBX;
  void *extraout_RBX_00;
  undefined8 extraout_RBX_01;
  void *extraout_RBX_02;
  void *extraout_RBX_03;
  void *extraout_RBX_04;
  void *extraout_RBX_05;
  void *extraout_RBX_06;
  void *extraout_RBX_07;
  void *x_00;
  void *extraout_RBX_08;
  void *extraout_RBX_09;
  void *extraout_RBX_10;
  void *extraout_RBX_11;
  void *extraout_RBX_12;
  void *extraout_RBX_13;
  void *extraout_RBX_14;
  void *extraout_RBX_15;
  int iVar10;
  internal_runtime_maps_Map *extraout_RDI;
  internal_runtime_maps_Map *extraout_RDI_00;
  void *extraout_RDI_01;
  void *extraout_RDI_02;
  int iVar11;
  undefined8 *puVar12;
  undefined8 *extraout_R11;
  undefined8 *extraout_R11_00;
  undefined8 *extraout_R11_01;
  undefined8 *extraout_R11_02;
  undefined8 *extraout_R11_03;
  undefined8 *extraout_R11_04;
  undefined8 *extraout_R11_05;
  undefined8 *extraout_R11_06;
  undefined8 *extraout_R11_07;
  undefined8 *extraout_R11_08;
  undefined8 *extraout_R11_09;
  undefined8 *extraout_R11_10;
  uintptr *extraout_R11_11;
  undefined8 *extraout_R11_12;
  undefined8 *extraout_R11_13;
  undefined8 *extraout_R11_14;
  undefined8 *extraout_R11_15;
  undefined8 *extraout_R11_16;
  undefined8 *extraout_R11_17;
  undefined8 *extraout_R11_18;
  undefined8 *extraout_R11_19;
  undefined8 *extraout_R11_20;
  undefined8 *extraout_R11_21;
  undefined8 *extraout_R11_22;
  undefined8 *extraout_R11_23;
  undefined8 *extraout_R11_24;
  undefined8 *extraout_R11_25;
  undefined8 *extraout_R11_26;
  uintptr *extraout_R11_27;
  undefined8 *extraout_R11_28;
  undefined8 *extraout_R11_29;
  int unaff_R14;
  bool bVar13;
  undefined8 *in_XMM15_Qa;
  undefined8 *in_XMM15_Qb;
  main_Router *pmStack0000000000000008;
  interface___ in_stack_fffffffffffffec8;
  int in_stack_fffffffffffffed8;
  undefined2 local_114;
  byte local_112;
  undefined1 local_111;
  undefined8 local_110;
  undefined8 local_108;
  int local_100;
  int local_f8;
  void *local_f0;
  uint64 local_e8;
  uint64 uStack_e0;
  uint64 local_d8;
  undefined8 local_d0;
  func________uint8__error_ **local_c8;
  map_string_interface___ ~r0_local;
  map_string_interface___ local_b8;
  internal_runtime_maps_Map *local_b0;
  internal_runtime_maps_Map *local_a8;
  undefined1 local_a0 [24];
  undefined8 *puStack_88;
  internal_runtime_maps_Map *local_30;
  internal_runtime_maps_Map *local_28;
  undefined8 local_20;
  uintptr local_18;
  internal_runtime_maps_Map *local_10;
  
  pmStack0000000000000008 = r;
                    /* Unresolved local var: map[string]uint64 drops@[???]
                       Unresolved local var: map[string]uint64 lanes@[???]
                       Unresolved local var: map[string]interface_{} result@[???] */
  while (&local_b8 <= *(map_string_interface___ **)(unaff_R14 + 0x10)) {
    runtime_morestack_noctxt();
  }
  local_111 = 0;
  ~r0_local = (map_string_interface___)0x0;
  LOCK();
  bVar13 = (pmStack0000000000000008->mu).mu.state == 0;
  if (bVar13) {
    (pmStack0000000000000008->mu).mu.state = 1;
  }
  UNLOCK();
  if (!bVar13) {
    internal_sync___Mutex__lockSlow(&(pmStack0000000000000008->mu).mu);
  }
  local_a0._0_8_ = main___Router__Snapshot_deferwrap1;
  local_a0._8_8_ = &pmStack0000000000000008->mu;
  local_10 = (internal_runtime_maps_Map *)local_a0;
  local_111 = 1;
  runtime_makemap_small(local_10);
  local_a8 = ~r0_00;
  runtime_makemap_small(~r0_00);
                    /* Unresolved local var: uint64 value@[???]
                       Unresolved local var: string key@[???] */
  local_b0 = extraout_RAX;
  local_a0._16_8_ = in_XMM15_Qa;
  puStack_88 = in_XMM15_Qb;
  runtime_mapIterStart
            ((internal_abi_MapType *)&DAT_00a6b890,
             (internal_runtime_maps_Map *)pmStack0000000000000008->queue->drops,
             (internal_runtime_maps_Iter *)(local_a0 + 0x10));
  while ((undefined8 *)local_a0._16_8_ != (undefined8 *)0x0) {
    local_108 = *puStack_88;
    runtime_mapassign_faststr
              ((internal_abi_MapType *)&DAT_00a6b890,local_a8,(string)in_stack_fffffffffffffec8,
               *(void **)local_a0._16_8_);
    *extraout_RAX_00 = local_108;
    runtime_mapIterNext((internal_runtime_maps_Iter *)(local_a0 + 0x10));
  }
                    /* Unresolved local var: uint64 value@[???]
                       Unresolved local var: string key@[???] */
  local_a0._16_8_ = in_XMM15_Qa;
  puStack_88 = in_XMM15_Qb;
  runtime_mapIterStart
            ((internal_abi_MapType *)&DAT_00a6b890,
             (internal_runtime_maps_Map *)pmStack0000000000000008->queue->laneDrops,
             (internal_runtime_maps_Iter *)(local_a0 + 0x10));
  piVar6 = extraout_RDI;
  while ((undefined8 *)local_a0._16_8_ != (undefined8 *)0x0) {
    local_110 = *puStack_88;
    runtime_mapassign_faststr
              ((internal_abi_MapType *)&DAT_00a6b890,local_b0,(string)in_stack_fffffffffffffec8,
               *(void **)local_a0._16_8_);
    *extraout_RAX_01 = local_110;
    runtime_mapIterNext((internal_runtime_maps_Iter *)(local_a0 + 0x10));
    piVar6 = extraout_RDI_00;
  }
  runtime_makemap((internal_abi_MapType *)&DAT_00a6b450,0xe,(internal_runtime_maps_Map *)0x0,piVar6)
  ;
  local_114 = *(undefined2 *)pmStack0000000000000008->active;
  local_b8 = extraout_RAX_02;
  runtime_convTnoptr((internal_abi_Type *)&DAT_00a5e860,&local_114,~r0_01);
  local_18 = extraout_RAX_03;
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
             (string)in_stack_fffffffffffffec8,&DAT_0075d2d8);
  *extraout_RAX_04 = &DAT_00a5e860;
  puVar12 = extraout_RAX_04;
  if (runtime_writeBarrier._0_4_ != 0) {
    uVar3 = extraout_RAX_04[1];
    runtime_gcWriteBarrier2();
    *extraout_R11 = local_18;
    extraout_R11[1] = uVar3;
    puVar12 = extraout_RAX_05;
  }
  puVar12[1] = local_18;
  if ((pmStack0000000000000008->active[0] == false) || (pmStack0000000000000008->active[1] == false)
     ) {
    local_112 = 0;
  }
  else if (pmStack0000000000000008->bulkCarriers == 1) {
    local_112 = 1;
  }
  else {
    local_112 = pmStack0000000000000008->active[2];
  }
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
             (string)in_stack_fffffffffffffec8,
             "connectedpriority_127.0.0.1:protocolnative_gointerfacerate_mbpsrss_bytesBigEndianWednesdaySeptemberlocaltimefiles,dnsdns,filesipv6-icmpattempts:net/http.HTTP/1.1 HTTP/1.0 <a href=\"See OtherUse ProxyForbiddenNot FoundToo Earlycontinuedinterruptbus errortimerSendpollCachetypelinksprofBlockstackpoolhchanLeafwbufSpansxRegAllocspanSPMCsGC (idle)mSpanDeadinittracescavtracepanicwaitchan sendpreemptedcoroutinesignal 32signal 33signal 34signal 35signal 36signal 37signal 38signal 39signal 40signal 41signal 42signal 43signal 44signal 45signal 46signal 47signal 48signal 49signal 50signal 51signal 52signal 53signal 54signal 55signal 56signal 57signal 58signal 59signal 60signal 61signal 62signal 63signal 64copystackLINUX_2.6finalizer ms cpu,  (forced) wbuf1.n= wbuf2.n= s.limit= s.state= B work ( B exp.)  marked   unmarked in use)\n, size = bad prune, tail = newosprocrecover:  not in [ , goid= ctxt != 0, oldval=, newval= threads=: status= blocked= lockedg=atomicor8 runtime= sigcode= m->curg=(unknown)total < 0traceback (leaked)(durable)} stack=[ gp.goid= lockedm=ML-DSA-44ML-DSA-65ML-DSA-87%s %x %x\nMLKEM1024config_idHandshakein number of type ParseBoolParseUintInheritedcomplex64invalid nreflect: funcargs(bad indirInterfacepclmulqdqrwxrwxrwx244140625ClassINETAuthorityquestions%s %q: %sempty urlimage/bmpimage/gifvideo/mp4image/pngvideo/avifont/woffforwarded[%v = %d]data_flowauthority/cpu.max"
            );
  *extraout_RAX_06 = &DAT_00a8ab18;
  uVar9 = (uint)local_112;
  puVar12 = extraout_RAX_06;
  pvVar7 = extraout_RBX;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier1();
    *extraout_R11_00 = extraout_RCX;
    puVar12 = extraout_RAX_07;
    pvVar7 = extraout_RBX_00;
  }
  puVar12[1] = runtime_staticuint64s + uVar9 * 8;
  runtime_convT64(pmStack0000000000000008->dropped,pvVar7);
  local_18 = extraout_RAX_08;
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
             (string)in_stack_fffffffffffffec8,&DAT_0075cd42);
  *extraout_RAX_09 = &DAT_00a8a918;
  puVar12 = extraout_RAX_09;
  if (runtime_writeBarrier._0_4_ != 0) {
    uVar3 = extraout_RAX_09[1];
    runtime_gcWriteBarrier2();
    *extraout_R11_01 = local_18;
    extraout_R11_01[1] = uVar3;
    puVar12 = extraout_RAX_10;
  }
  puVar12[1] = local_18;
  local_c8 = pmStack0000000000000008->readBatch;
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
             (string)in_stack_fffffffffffffec8,
             "native_tun_read_batchpriority_queue_age_msinvalid carrier countinvalid carrier tuplereflect.Value.Complextime zone offset hourunsupported operationflag %q begins with -%s flag redefined: %ssingle-request-reopenparsenetlinkrouteattrfeature not supportedtoo many Host headersmalformed Host header%03d status code %d\r\nPrecondition RequiredInternal Server Errorblock device requiredread-only file systempackage not installedlink has been severedstate not recoverabletrace/breakpoint trapuser defined signal 1user defined signal 2virtual timer expiredIPv4 address too longunexpected slice sizekey is not comparablenegative shift amountdataindependenttimingsystem goroutine wait/gc/heap/allocs:bytesruntime: work.nwait=  previous allocCount=, levelBits[level] = runtime: searchIdx = profiler hash bucketsruntime: mappedReady=runtime: totalMapped=defer on system stackpanic on system stackasync stack too large_cgo_unsetenv missingstartm: m is spinningstartlockedm: m has pfindRunnable: wrong ppreempt at unknown pcreleasep: invalid argcheckdead: runnable g from outside bubble\nruntime: newstack at runtime: newstack sp=runtime: confused by timer data corruptionbufio: negative countdecompression failureunsupported extensiontls: KeyLogWriter: %wMLDSA44MLDSA65MLDSA87cipher_suites aead_id of unexported methodunexpected value stepreflect.Value.SetZeroreflect.Value.Pointerreflect.Value.SetUintreflectlite.Value.Lenbad type in compare: 186264514923095703125931322574615478515625NO_RFC7540_PRIORITIESUNKNOWN_FRAME_TYPE_%dframe_ping_has_streamover_max_streams_racetoo_many_early_resetsconcurrent map writes/proc/self/mountinfo"
            );
  *extraout_RAX_11 = &DAT_00a8ab18;
  bVar13 = local_c8 != (func________uint8__error_ **)0x0;
  puVar12 = extraout_RAX_11;
  if (runtime_writeBarrier._0_4_ != 0) {
    runtime_gcWriteBarrier1();
    *extraout_R11_02 = extraout_RCX_00;
    puVar12 = extraout_RAX_12;
  }
  puVar12[1] = runtime_staticuint64s + (uint)bVar13 * 8;
  main___Router__sendStatusSnapshotLocked(pmStack0000000000000008,in_stack_fffffffffffffec8);
  local_d0 = extraout_RAX_13;
  local_20 = extraout_RBX_01;
  runtime_mapassign_faststr
            ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
             (string)in_stack_fffffffffffffec8,
             "native_send_lanesflow_queue_limitsbulk_target_bytesreflect.Value.IntTime.AppendText: corrupt zip file fractional second0123456789ABCDEFX0123456789abcdefxTransfer-EncodingIf-Modified-Sincemessage too largeunencrypted_http2Moved PermanentlyFailed DependencyToo Many Requestspidfd_send_signalinternal/runtime/truncated profilemalformed profileexec format errorpermission deniedno data availablestale file handlewrong medium typecontainermaxprocsgoroutine profileAllThreadsSyscallGC assist markingselect (no cases)sync.RWMutex.Lockwait for GC cycletrace proc statusSIGINT: interruptSIGBUS: bus errorSIGCONT: continuesync.(*Cond).Wait: missing method invalid addrBytesinvalid wordBytesnotetsleepg on g0bad TinySizeClassimmortal metadataruntime: pointer g already scannedmark - bad statusscanObject n == 0swept cached spanmarkBits overflowruntime: summary[runtime: level = , p.searchAddr = futexwakeup addr=, 0, {interval: {ns}}, nil) errno=results: got {r1=removed GODEBUG \"thread exhaustionlocked m0 woke upentersyscallblock spinningthreads=gp.waiting != niltaggedPointerPackunknown caller pcstack: frame={sp:trace arena allocruntime: nameOff runtime: typeOff runtime: textOff decryption failedhandshake failureillegal parametermissing extensionunrecognized nameat start of valueinvalid bit size unknown type kind has invalid namereflect: call of reflect.Value.Capreflect.Value.Lenreflect: New(nil)1192092895507812559604644775390625 from a write of urlmaxqueryparamsmultipartmaxpartsinvalid stream IDNewConnContextKeyCOMPRESSION_ERRORENHANCE_YOUR_CALMHTTP_1_1_REQUIREDHEADER_TABLE_SIZEframe_ping_lengthtruncated headersbogus greeting %qreset_idle_streamtransfer-encodingwinreadlinkvolume/etc/ssl/cert.peminvalid BMPStringinvalid IA5Stringunexpected resultunsupported curve060102150405Z0700BUG: invalid kindAppendText methodunknown option %Tif-modified-sincex-forwarded-proto%%!%c(big.Int=%s)divisor too largeinteger too largeKAS-ECC-SSC P-256mlkem: PCT failedinvalid pool HELLOcarrier_sent_bytesinvalid shape ratepage exceeds boundactive_connectionscan..." /* TRUNCATED STRING LITERAL */
            );
  *extraout_RAX_14 = local_d0;
  puVar12 = extraout_RAX_14;
  pvVar7 = extraout_RDI_01;
  if (runtime_writeBarrier._0_4_ != 0) {
    uVar3 = extraout_RAX_14[1];
    runtime_gcWriteBarrier2();
    *extraout_R11_03 = local_20;
    extraout_R11_03[1] = uVar3;
    puVar12 = extraout_RAX_15;
    pvVar7 = extraout_RDI_02;
  }
  puVar12[1] = local_20;
                    /* Unresolved local var:
                       []go.shape.struct_{_FirstUnix_float64_"json:\"first_unix\"";_LastUnix_float64_"json:\"last_unix\"";_Lane_int_"json:\"lane\"";_Overflow_uint64_"json:\"overflow\"";_Age_uint64_"json:\"age\"";_Flows_uint64_"json:\"flows\"";_QueueBytes_[2]int_"json:\"queue_bytes\""_}
                       result@[???]
                       Unresolved local var: int i@[???] */
  iVar2 = (pmStack0000000000000008->dropEvents).count;
  runtime_makeslice((internal_abi_Type *)&DAT_00abec88,iVar2,iVar2,pvVar7);
  iVar2 = (pmStack0000000000000008->dropEvents).count;
  iVar10 = 0;
  while( true ) {
    if (iVar2 <= iVar10) {
      val.cap = in_stack_fffffffffffffed8;
      val.array = (uint8 *)in_stack_fffffffffffffec8._type;
      val.len = (int)in_stack_fffffffffffffec8.data;
      runtime_convTslice(val,x);
      local_18 = extraout_RAX_16;
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
                 (string)in_stack_fffffffffffffec8,&DAT_00762d1a);
      *extraout_RAX_17 = &DAT_00a61d98;
      puVar12 = extraout_RAX_17;
      if (runtime_writeBarrier._0_4_ != 0) {
        uVar3 = extraout_RAX_17[1];
        runtime_gcWriteBarrier2();
        *extraout_R11_04 = local_18;
        extraout_R11_04[1] = uVar3;
        puVar12 = extraout_RAX_18;
      }
      puVar12[1] = local_18;
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
                 (string)in_stack_fffffffffffffec8,
                 "flow_queue_dropsflow_queue_bytesinvalid endpointinvalid listenercannot open page/proc/self/statm.native-status-*invalid v4 HELLOinvalid v5 HELLObinary.BigEndiantime: bad [0-9]*0123456789abcdefinvalid duration/etc/resolv.confhostLookupOrder=non-IPv4 addressnon-IPv6 addressunknown network no colon on linehttpcookiemaxnumContent-EncodingUnencryptedHTTP2Already ReportedMultiple ChoicesPayment RequiredUpgrade Requiredinvalid argumentinvalid exchangeobject is remotemessage too longno route to hostremote I/O errorstopped (signal)context canceledinteger overflowdecoratemappingsgcshrinkstackofftracefpunwindoffGC scavenge waitGC worker (idle)page trace flushselect (durable)SIGNONE: no trap__vdso_getrandomheap reservation/gc/gogc:percent, not a functiongc: unswept span KiB work (bg),  mheap.sweepgen=runtime: nelems=workbuf is emptymSpanList.removemSpanList.insertbad special kindpage alloc indexbad summary dataruntime: addr = runtime: base = runtime: head =  already; errno=\nruntime stack:\ninvalid g statusGOTRACEBACK=nonebad g transitionschedule: in cgoreflect mismatch untyped locals missing stackmapbad symbol tablenon-Go function\npointerless type not in ranges:\ngetrandom statessigaction failedno renegotiationSignatureScheme(len out of rangeGo struct field : value of type GODEBUG: value \"2384185791015625invalid bit size0123456789ABCDEFinvalid dns nameRCodeFormatErrorunpacking headerinvalid host: %wProxy-ConnectionWww-AuthenticateContent-Languageapplication/wasmHalfClosedRemoteSETTINGS_TIMEOUTFRAME_SIZE_ERRORinvalid settingssetting_win_sizestream_went_downover_max_streamscontent-encodingallowmultiplevcscryptocustomranddataEnciphermentinvalid key sizeTLSv1.3-SHA2-256TLSv1.2-SHA2-256content-languagecontent-locationwww-authenticateinvalid encodingdivision by zerolength too largeavx512vpclmulqdqpriority_overflownative_send_lanesflow_queue_limitsbulk_target_bytesreflect.Value.IntTime.AppendText: corrupt zip file fractional second0123456789ABCDEFX0123456789abcdefxTransfer-EncodingIf-Modified-Sincemessage too largeunencrypted_http2Mo..." /* TRUNCATED STRING LITERAL */
                );
      *extraout_RAX_19 = &DAT_00a6b890;
      puVar12 = extraout_RAX_19;
      if (runtime_writeBarrier._0_4_ != 0) {
        uVar3 = extraout_RAX_19[1];
        runtime_gcWriteBarrier2();
        *extraout_R11_05 = local_a8;
        extraout_R11_05[1] = uVar3;
        puVar12 = extraout_RAX_20;
      }
      puVar12[1] = local_a8;
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
                 (string)in_stack_fffffffffffffec8,
                 "flow_lane_dropsflow_queue_peak: cannot parse ,M3.2.0,M11.1.0missing addressunknown networkPartial ContentRequest TimeoutLength RequiredNot ImplementedGateway Timeoutunexpected typebad trailer keyAccept-Encodingnegative offsetnot a directorycopy_file_range/proc/self/mapsno such processadvertise errornetwork is downno medium foundkey has expiredbad system callcomputeMaxProcsupdateMaxProcsGallocmRInternalGC (fractional)write heap dumpasyncpreemptoffcheckfinalizerstracebacklabelsforce gc (idle)sync.Mutex.Lockruntime.Goschedmalloc deadlockruntime error: scan missed a gmisaligned maskruntime: min = runtime: inUse=runtime: max = requested skip=bad panic stackrecovery failedmorestack on g0stopm holding pstartm: m has ppreempt SPWRITEmissing mcache?ms: gomaxprocs=randinit missed]\n\tmorebuf={pc:: no frame (sp=runtime: frame ts set in timertraceback stuckunexpected kindrecord overflowbad certificatePKCS1WithSHA256PKCS1WithSHA384PKCS1WithSHA512ClientAuthType(extensions typeextensions dataunknown versionclient finishedserver finishedinvalid argSize<invalid Value>476837158203125invalid bitSizeinvalid pointerurlstrictcolonsAccept-LanguageX-Forwarded-For/etc/mime.typesapplication/pdfapplication/zipapplication/oggfont/collectionPRIORITY_UPDATEHalfClosedLocalnegative updatex-forwarded-forhttp2xconnect=1trailers_pseudobad_path_methodnot in a cgroupincomplete linejstmpllitinterptarinsecurepathx509usepolicieszipinsecurepathx509keypairleafinvalid integerkeyEnciphermentunsupported KEM0601021504Z0700escape sequenceJan _2 15:04:05accept-encodingaccept-languageinvalid booleannon-minimal tagunknown Go typeavx512vpopcntdqflow_queue_dropsflow_queue_bytesinvalid endpointinvalid listenercannot open page/proc/self/statm.native-status-*invalid v4 HELLOinvalid v5 HELLObinary.BigEndiantime: bad [0-9]*0123456789abcdefinvalid duration/etc/resolv.confhostLookupOrder=non-IPv4 addressnon-IPv6 addressunknown network no colon on linehttpcookiemaxnumContent-EncodingUnencryptedHTTP2Already ReportedMultiple ChoicesPayment RequiredUpgrade Requiredinvalid argu..." /* TRUNCATED STRING LITERAL */
                );
      *extraout_RAX_21 = &DAT_00a6b890;
      puVar12 = extraout_RAX_21;
      pvVar7 = extraout_RBX_02;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier2();
        *extraout_R11_06 = local_b0;
        extraout_R11_06[1] = extraout_RCX_01;
        puVar12 = extraout_RAX_22;
        pvVar7 = extraout_RBX_03;
      }
      puVar12[1] = local_b0;
      runtime_convT64(pmStack0000000000000008->queue->peak,pvVar7);
      local_18 = extraout_RAX_23;
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
                 (string)in_stack_fffffffffffffec8,
                 "flow_queue_peak: cannot parse ,M3.2.0,M11.1.0missing addressunknown networkPartial ContentRequest TimeoutLength RequiredNot ImplementedGateway Timeoutunexpected typebad trailer keyAccept-Encodingnegative offsetnot a directorycopy_file_range/proc/self/mapsno such processadvertise errornetwork is downno medium foundkey has expiredbad system callcomputeMaxProcsupdateMaxProcsGallocmRInternalGC (fractional)write heap dumpasyncpreemptoffcheckfinalizerstracebacklabelsforce gc (idle)sync.Mutex.Lockruntime.Goschedmalloc deadlockruntime error: scan missed a gmisaligned maskruntime: min = runtime: inUse=runtime: max = requested skip=bad panic stackrecovery failedmorestack on g0stopm holding pstartm: m has ppreempt SPWRITEmissing mcache?ms: gomaxprocs=randinit missed]\n\tmorebuf={pc:: no frame (sp=runtime: frame ts set in timertraceback stuckunexpected kindrecord overflowbad certificatePKCS1WithSHA256PKCS1WithSHA384PKCS1WithSHA512ClientAuthType(extensions typeextensions dataunknown versionclient finishedserver finishedinvalid argSize<invalid Value>476837158203125invalid bitSizeinvalid pointerurlstrictcolonsAccept-LanguageX-Forwarded-For/etc/mime.typesapplication/pdfapplication/zipapplication/oggfont/collectionPRIORITY_UPDATEHalfClosedLocalnegative updatex-forwarded-forhttp2xconnect=1trailers_pseudobad_path_methodnot in a cgroupincomplete linejstmpllitinterptarinsecurepathx509usepolicieszipinsecurepathx509keypairleafinvalid integerkeyEnciphermentunsupported KEM0601021504Z0700escape sequenceJan _2 15:04:05accept-encodingaccept-languageinvalid booleannon-minimal tagunknown Go typeavx512vpopcntdqflow_queue_dropsflow_queue_bytesinvalid endpointinvalid listenercannot open page/proc/self/statm.native-status-*invalid v4 HELLOinvalid v5 HELLObinary.BigEndiantime: bad [0-9]*0123456789abcdefinvalid duration/etc/resolv.confhostLookupOrder=non-IPv4 addressnon-IPv6 addressunknown network no colon on linehttpcookiemaxnumContent-EncodingUnencryptedHTTP2Already ReportedMultiple ChoicesPayment RequiredUpgrade Requiredinvalid argumentinvalid exc..." /* TRUNCATED STRING LITERAL */
                );
      *extraout_RAX_24 = &DAT_00a8a958;
      puVar12 = extraout_RAX_24;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier2();
        *extraout_R11_07 = local_18;
        extraout_R11_07[1] = extraout_RCX_02;
        puVar12 = extraout_RAX_25;
      }
      puVar12[1] = local_18;
      runtime_convTnoptr((internal_abi_Type *)&DAT_00a5e8a8,pmStack0000000000000008->queue->bytes,
                         pmStack0000000000000008);
      local_18 = extraout_RAX_26;
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
                 (string)in_stack_fffffffffffffec8,
                 "flow_queue_bytesinvalid endpointinvalid listenercannot open page/proc/self/statm.native-status-*invalid v4 HELLOinvalid v5 HELLObinary.BigEndiantime: bad [0-9]*0123456789abcdefinvalid duration/etc/resolv.confhostLookupOrder=non-IPv4 addressnon-IPv6 addressunknown network no colon on linehttpcookiemaxnumContent-EncodingUnencryptedHTTP2Already ReportedMultiple ChoicesPayment RequiredUpgrade Requiredinvalid argumentinvalid exchangeobject is remotemessage too longno route to hostremote I/O errorstopped (signal)context canceledinteger overflowdecoratemappingsgcshrinkstackofftracefpunwindoffGC scavenge waitGC worker (idle)page trace flushselect (durable)SIGNONE: no trap__vdso_getrandomheap reservation/gc/gogc:percent, not a functiongc: unswept span KiB work (bg),  mheap.sweepgen=runtime: nelems=workbuf is emptymSpanList.removemSpanList.insertbad special kindpage alloc indexbad summary dataruntime: addr = runtime: base = runtime: head =  already; errno=\nruntime stack:\ninvalid g statusGOTRACEBACK=nonebad g transitionschedule: in cgoreflect mismatch untyped locals missing stackmapbad symbol tablenon-Go function\npointerless type not in ranges:\ngetrandom statessigaction failedno renegotiationSignatureScheme(len out of rangeGo struct field : value of type GODEBUG: value \"2384185791015625invalid bit size0123456789ABCDEFinvalid dns nameRCodeFormatErrorunpacking headerinvalid host: %wProxy-ConnectionWww-AuthenticateContent-Languageapplication/wasmHalfClosedRemoteSETTINGS_TIMEOUTFRAME_SIZE_ERRORinvalid settingssetting_win_sizestream_went_downover_max_streamscontent-encodingallowmultiplevcscryptocustomranddataEnciphermentinvalid key sizeTLSv1.3-SHA2-256TLSv1.2-SHA2-256content-languagecontent-locationwww-authenticateinvalid encodingdivision by zerolength too largeavx512vpclmulqdqpriority_overflownative_send_lanesflow_queue_limitsbulk_target_bytesreflect.Value.IntTime.AppendText: corrupt zip file fractional second0123456789ABCDEFX0123456789abcdefxTransfer-EncodingIf-Modified-Sincemessage too largeunencrypted_http2Moved PermanentlyF..." /* TRUNCATED STRING LITERAL */
                );
      piVar8 = (internal_abi_Type *)&DAT_00a5e8a8;
      *extraout_RAX_27 = &DAT_00a5e8a8;
      puVar12 = extraout_RAX_27;
      if (runtime_writeBarrier._0_4_ != 0) {
        uVar3 = extraout_RAX_27[1];
        runtime_gcWriteBarrier2();
        *extraout_R11_08 = local_18;
        extraout_R11_08[1] = uVar3;
        puVar12 = extraout_RAX_28;
        piVar8 = extraout_RCX_03;
      }
      puVar12[1] = local_18;
      runtime_convTnoptr(piVar8,pmStack0000000000000008->queue->limits,piVar8);
      local_18 = extraout_RAX_29;
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
                 (string)in_stack_fffffffffffffec8,
                 "flow_queue_limitsbulk_target_bytesreflect.Value.IntTime.AppendText: corrupt zip file fractional second0123456789ABCDEFX0123456789abcdefxTransfer-EncodingIf-Modified-Sincemessage too largeunencrypted_http2Moved PermanentlyFailed DependencyToo Many Requestspidfd_send_signalinternal/runtime/truncated profilemalformed profileexec format errorpermission deniedno data availablestale file handlewrong medium typecontainermaxprocsgoroutine profileAllThreadsSyscallGC assist markingselect (no cases)sync.RWMutex.Lockwait for GC cycletrace proc statusSIGINT: interruptSIGBUS: bus errorSIGCONT: continuesync.(*Cond).Wait: missing method invalid addrBytesinvalid wordBytesnotetsleepg on g0bad TinySizeClassimmortal metadataruntime: pointer g already scannedmark - bad statusscanObject n == 0swept cached spanmarkBits overflowruntime: summary[runtime: level = , p.searchAddr = futexwakeup addr=, 0, {interval: {ns}}, nil) errno=results: got {r1=removed GODEBUG \"thread exhaustionlocked m0 woke upentersyscallblock spinningthreads=gp.waiting != niltaggedPointerPackunknown caller pcstack: frame={sp:trace arena allocruntime: nameOff runtime: typeOff runtime: textOff decryption failedhandshake failureillegal parametermissing extensionunrecognized nameat start of valueinvalid bit size unknown type kind has invalid namereflect: call of reflect.Value.Capreflect.Value.Lenreflect: New(nil)1192092895507812559604644775390625 from a write of urlmaxqueryparamsmultipartmaxpartsinvalid stream IDNewConnContextKeyCOMPRESSION_ERRORENHANCE_YOUR_CALMHTTP_1_1_REQUIREDHEADER_TABLE_SIZEframe_ping_lengthtruncated headersbogus greeting %qreset_idle_streamtransfer-encodingwinreadlinkvolume/etc/ssl/cert.peminvalid BMPStringinvalid IA5Stringunexpected resultunsupported curve060102150405Z0700BUG: invalid kindAppendText methodunknown option %Tif-modified-sincex-forwarded-proto%%!%c(big.Int=%s)divisor too largeinteger too largeKAS-ECC-SSC P-256mlkem: PCT failedinvalid pool HELLOcarrier_sent_bytesinvalid shape ratepage exceeds boundactive_connectionscannot be negativere..." /* TRUNCATED STRING LITERAL */
                );
      *extraout_RAX_30 = &DAT_00a5e8a8;
      puVar12 = extraout_RAX_30;
      pvVar7 = extraout_RBX_04;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier2();
        *extraout_R11_09 = local_18;
        extraout_R11_09[1] = extraout_RCX_04;
        puVar12 = extraout_RAX_31;
        pvVar7 = extraout_RBX_05;
      }
      puVar12[1] = local_18;
      runtime_convT64(pmStack0000000000000008->readPackets,pvVar7);
      local_18 = extraout_RAX_32;
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
                 (string)in_stack_fffffffffffffec8,&DAT_0075d2e4);
      *extraout_RAX_33 = &DAT_00a8a918;
      puVar12 = extraout_RAX_33;
      pvVar7 = extraout_RBX_06;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier2();
        *extraout_R11_10 = local_18;
        extraout_R11_10[1] = extraout_RCX_05;
        puVar12 = extraout_RAX_34;
        pvVar7 = extraout_RBX_07;
      }
      puVar12[1] = local_18;
      runtime_convT64(pmStack0000000000000008->writtenPackets,pvVar7);
      local_18 = extraout_RAX_35;
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
                 (string)in_stack_fffffffffffffec8,
                 "written_packetsflow_lane_dropsflow_queue_peak: cannot parse ,M3.2.0,M11.1.0missing addressunknown networkPartial ContentRequest TimeoutLength RequiredNot ImplementedGateway Timeoutunexpected typebad trailer keyAccept-Encodingnegative offsetnot a directorycopy_file_range/proc/self/mapsno such processadvertise errornetwork is downno medium foundkey has expiredbad system callcomputeMaxProcsupdateMaxProcsGallocmRInternalGC (fractional)write heap dumpasyncpreemptoffcheckfinalizerstracebacklabelsforce gc (idle)sync.Mutex.Lockruntime.Goschedmalloc deadlockruntime error: scan missed a gmisaligned maskruntime: min = runtime: inUse=runtime: max = requested skip=bad panic stackrecovery failedmorestack on g0stopm holding pstartm: m has ppreempt SPWRITEmissing mcache?ms: gomaxprocs=randinit missed]\n\tmorebuf={pc:: no frame (sp=runtime: frame ts set in timertraceback stuckunexpected kindrecord overflowbad certificatePKCS1WithSHA256PKCS1WithSHA384PKCS1WithSHA512ClientAuthType(extensions typeextensions dataunknown versionclient finishedserver finishedinvalid argSize<invalid Value>476837158203125invalid bitSizeinvalid pointerurlstrictcolonsAccept-LanguageX-Forwarded-For/etc/mime.typesapplication/pdfapplication/zipapplication/oggfont/collectionPRIORITY_UPDATEHalfClosedLocalnegative updatex-forwarded-forhttp2xconnect=1trailers_pseudobad_path_methodnot in a cgroupincomplete linejstmpllitinterptarinsecurepathx509usepolicieszipinsecurepathx509keypairleafinvalid integerkeyEnciphermentunsupported KEM0601021504Z0700escape sequenceJan _2 15:04:05accept-encodingaccept-languageinvalid booleannon-minimal tagunknown Go typeavx512vpopcntdqflow_queue_dropsflow_queue_bytesinvalid endpointinvalid listenercannot open page/proc/self/statm.native-status-*invalid v4 HELLOinvalid v5 HELLObinary.BigEndiantime: bad [0-9]*0123456789abcdefinvalid duration/etc/resolv.confhostLookupOrder=non-IPv4 addressnon-IPv6 addressunknown network no colon on linehttpcookiemaxnumContent-EncodingUnencryptedHTTP2Already ReportedMultiple ChoicesPayment RequiredUpgrade Requi..." /* TRUNCATED STRING LITERAL */
                );
      extraout_RAX_36->used = (uint64)&DAT_00a8a918;
      piVar6 = extraout_RAX_36;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier2();
        *extraout_R11_11 = local_18;
        extraout_R11_11[1] = extraout_RCX_06;
        piVar6 = extraout_RAX_37;
      }
      piVar6->seed = local_18;
      runtime_makemap_small(piVar6);
      local_28 = extraout_RAX_38;
      runtime_convT64((pmStack0000000000000008->budget).limit,x_00);
      local_18 = extraout_RAX_39;
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6b450,local_28,(string)in_stack_fffffffffffffec8,
                 "bulk_target_bytesreflect.Value.IntTime.AppendText: corrupt zip file fractional second0123456789ABCDEFX0123456789abcdefxTransfer-EncodingIf-Modified-Sincemessage too largeunencrypted_http2Moved PermanentlyFailed DependencyToo Many Requestspidfd_send_signalinternal/runtime/truncated profilemalformed profileexec format errorpermission deniedno data availablestale file handlewrong medium typecontainermaxprocsgoroutine profileAllThreadsSyscallGC assist markingselect (no cases)sync.RWMutex.Lockwait for GC cycletrace proc statusSIGINT: interruptSIGBUS: bus errorSIGCONT: continuesync.(*Cond).Wait: missing method invalid addrBytesinvalid wordBytesnotetsleepg on g0bad TinySizeClassimmortal metadataruntime: pointer g already scannedmark - bad statusscanObject n == 0swept cached spanmarkBits overflowruntime: summary[runtime: level = , p.searchAddr = futexwakeup addr=, 0, {interval: {ns}}, nil) errno=results: got {r1=removed GODEBUG \"thread exhaustionlocked m0 woke upentersyscallblock spinningthreads=gp.waiting != niltaggedPointerPackunknown caller pcstack: frame={sp:trace arena allocruntime: nameOff runtime: typeOff runtime: textOff decryption failedhandshake failureillegal parametermissing extensionunrecognized nameat start of valueinvalid bit size unknown type kind has invalid namereflect: call of reflect.Value.Capreflect.Value.Lenreflect: New(nil)1192092895507812559604644775390625 from a write of urlmaxqueryparamsmultipartmaxpartsinvalid stream IDNewConnContextKeyCOMPRESSION_ERRORENHANCE_YOUR_CALMHTTP_1_1_REQUIREDHEADER_TABLE_SIZEframe_ping_lengthtruncated headersbogus greeting %qreset_idle_streamtransfer-encodingwinreadlinkvolume/etc/ssl/cert.peminvalid BMPStringinvalid IA5Stringunexpected resultunsupported curve060102150405Z0700BUG: invalid kindAppendText methodunknown option %Tif-modified-sincex-forwarded-proto%%!%c(big.Int=%s)divisor too largeinteger too largeKAS-ECC-SSC P-256mlkem: PCT failedinvalid pool HELLOcarrier_sent_bytesinvalid shape ratepage exceeds boundactive_connectionscannot be negativereflect.Value.Uint:..." /* TRUNCATED STRING LITERAL */
                );
      *extraout_RAX_40 = &DAT_00a8a958;
      puVar12 = extraout_RAX_40;
      pvVar7 = extraout_RBX_08;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier2();
        *extraout_R11_12 = local_18;
        extraout_R11_12[1] = extraout_RCX_07;
        puVar12 = extraout_RAX_41;
        pvVar7 = extraout_RBX_09;
      }
      puVar12[1] = local_18;
      runtime_convT64((pmStack0000000000000008->budget).batch,pvVar7);
      local_18 = extraout_RAX_42;
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6b450,local_28,(string)in_stack_fffffffffffffec8,
                 &DAT_0075cd4d);
      *extraout_RAX_43 = &DAT_00a8a958;
      puVar12 = extraout_RAX_43;
      pvVar7 = extraout_RBX_10;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier2();
        *extraout_R11_13 = local_18;
        extraout_R11_13[1] = extraout_RCX_08;
        puVar12 = extraout_RAX_44;
        pvVar7 = extraout_RBX_11;
      }
      puVar12[1] = local_18;
      runtime_convT64((uint64)(pmStack0000000000000008->budget).ewmaMS,pvVar7);
      local_18 = extraout_RAX_45;
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6b450,local_28,(string)in_stack_fffffffffffffec8,
                 "drain_ewma_msbulk_carrierscarrier_slotsgo_heap_bytesgo_goroutinesnot available/etc/zoneinfoparsing time  out of rangeunknown unit  is too largeUsage of %s:\n (default %q) (default %v)lame referral/etc/servicesAuthorizationCache-ControlLast-ModifiedContent-RangeAccept-RangesIf-None-MatchReset ContentLoop Detectedlevel 3 resetexchange fulltimer expiredsrmount errorpower failurewakeableSleepprofMemActiveprofMemFuturetraceStackTabexecRInternaltestRInternalGC sweep waitsynctest.WaitSIGQUIT: quitSIGKILL: killout of memory is nil, not value method heap metadata span.base()=bad flushGen created at: \n, not pointer != sweepgen  MB globals,  work.nproc=  nStackRoots= flushedWork double unlock s.spanclass=GC span queue MB) workers=min too large-byte block (runtime: val=runtime: seq= failed with timer_settimefatal error: runtime: gp=  idlethreads= syscalltick=load64 failedxadd64 failedxchg64 failedmp.g0 stack [nil stackbase}\n\tsched={pc:, gp->status= pluginpath= : unknown pc  called from runtime: pid=tlsmaxrsasizeaccess denieduser canceledPKCS1WithSHA1ECDSAWithSHA1cipher_suitesCLIENT_RANDOMmaster secretkey expansioninvalid base dalTLDpSugct?3814697265625unknown errorname too long in host nameWINDOW_UPDATESTREAM_CLOSEDCONNECT_ERROR[FrameHeader unknown timersend_too_muchpath too longcrypto/subtlegocacheverifyhtml/templateinstallgorootinvalid ASN.1SHA256-RSAPSSSHA384-RSAPSSSHA512-RSAPSSemail addresstrailing dataSSL_CERT_FILEbad IV lengthMLKEM768-P256shared_secretinvalid UTF-8MarshalJSONTogzip, deflateaccept-rangesauthorizationcache-controlcontent-rangeif-none-matchlast-modifiedempty integerunsupported: HMAC-SHA2-256#failfipscastHKDF-SHA2-256carrier_epochsadaptive_queueContent-Lengthattached_total: extra text: /etc/protocolsinternal errorunknown mode: invalid methodPRI * HTTP/2.0Not Acceptableno such deviceis a directorytext file busyfile too largetoo many linkslevel 3 haltedlevel 2 haltedprotocol errortoo many userswindow changedprefix length invalid Prefixunexpected EOF.WithDeadline(userArenaStateGC (dedicated)read mem statsupdat..." /* TRUNCATED STRING LITERAL */
                );
      *extraout_RAX_46 = &DAT_00a8aad8;
      puVar12 = extraout_RAX_46;
      pvVar7 = extraout_RBX_12;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier2();
        *extraout_R11_14 = local_18;
        extraout_R11_14[1] = extraout_RCX_09;
        puVar12 = extraout_RAX_47;
        pvVar7 = extraout_RBX_13;
      }
      puVar12[1] = local_18;
      runtime_convT64((pmStack0000000000000008->budget).adjustments,pvVar7);
      local_18 = extraout_RAX_48;
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6b450,local_28,(string)in_stack_fffffffffffffec8,
                 &DAT_0075cd58);
      *extraout_RAX_49 = &DAT_00a8a918;
      puVar12 = extraout_RAX_49;
      if (runtime_writeBarrier._0_4_ != 0) {
        uVar3 = extraout_RAX_49[1];
        runtime_gcWriteBarrier2();
        *extraout_R11_15 = local_18;
        extraout_R11_15[1] = uVar3;
        puVar12 = extraout_RAX_50;
      }
      puVar12[1] = local_18;
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
                 (string)in_stack_fffffffffffffec8,
                 "adaptive_queueContent-Lengthattached_total: extra text: /etc/protocolsinternal errorunknown mode: invalid methodPRI * HTTP/2.0Not Acceptableno such deviceis a directorytext file busyfile too largetoo many linkslevel 3 haltedlevel 2 haltedprotocol errortoo many userswindow changedprefix length invalid Prefixunexpected EOF.WithDeadline(userArenaStateGC (dedicated)read mem statsupdatemaxprocsgcstoptheworldprofstackdepthtraceallocfreeGC assist waitfinalizer waitsync.Cond.WaitSIGABRT: aborts.allocCount= Value of type runtime: mmap(nil elem type! to finalizer  finalizers + GC worker initruntime: full=runtime: want=scan: class L MB; allocated allspans arrayscavenge indexno deferreturnbad restart PC, called from\n-thread limit\nstopm spinningruntime: p id  nmidlelocked= needspinning= schedticks=[ randinit twicestore64 failedsemaRoot queuebad allocCountbad span statestack overflow untyped args  out of range no module data in goroutine runtime: goid=bad record MACinvalid syntaxunsafe.Pointer on zero Valueunknown method1907348632812595367431640625RCodeNameErrorResourceHeaderunreachable:  Accept-CharsetDkim-SignaturePROTOCOL_ERRORINTERNAL_ERRORREFUSED_STREAMMAX_FRAME_SIZEfirst_settingsping_on_streamtrailers_boguscontent-lengthREQUEST_METHODmalformed filesyscall failedcrypto/fips140mime/multipartx509sha256skidasynctimerchanzero parameter/etc/ssl/certsMLKEM1024-P384surrogate pairunknown optionneed more dataaccept-charsetdata truncatedunknown dsbytelistener failedcollector_errorwritten_packetsflow_lane_dropsflow_queue_peak: cannot parse ,M3.2.0,M11.1.0missing addressunknown networkPartial ContentRequest TimeoutLength RequiredNot ImplementedGateway Timeoutunexpected typebad trailer keyAccept-Encodingnegative offsetnot a directorycopy_file_range/proc/self/mapsno such processadvertise errornetwork is downno medium foundkey has expiredbad system callcomputeMaxProcsupdateMaxProcsGallocmRInternalGC (fractional)write heap dumpasyncpreemptoffcheckfinalizerstracebacklabelsforce gc (idle)sync.Mutex.Lockruntime.Goschedmalloc deadlockruntime..." /* TRUNCATED STRING LITERAL */
                );
      *extraout_RAX_51 = &DAT_00a6b450;
      puVar12 = extraout_RAX_51;
      pvVar7 = extraout_RBX_14;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier2();
        *extraout_R11_16 = local_28;
        extraout_R11_16[1] = extraout_RCX_10;
        puVar12 = extraout_RAX_52;
        pvVar7 = extraout_RBX_15;
      }
      puVar12[1] = local_28;
      runtime_convT64(pmStack0000000000000008->bulkCarriers,pvVar7);
      local_18 = extraout_RAX_53;
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
                 (string)in_stack_fffffffffffffec8,
                 "bulk_carrierscarrier_slotsgo_heap_bytesgo_goroutinesnot available/etc/zoneinfoparsing time  out of rangeunknown unit  is too largeUsage of %s:\n (default %q) (default %v)lame referral/etc/servicesAuthorizationCache-ControlLast-ModifiedContent-RangeAccept-RangesIf-None-MatchReset ContentLoop Detectedlevel 3 resetexchange fulltimer expiredsrmount errorpower failurewakeableSleepprofMemActiveprofMemFuturetraceStackTabexecRInternaltestRInternalGC sweep waitsynctest.WaitSIGQUIT: quitSIGKILL: killout of memory is nil, not value method heap metadata span.base()=bad flushGen created at: \n, not pointer != sweepgen  MB globals,  work.nproc=  nStackRoots= flushedWork double unlock s.spanclass=GC span queue MB) workers=min too large-byte block (runtime: val=runtime: seq= failed with timer_settimefatal error: runtime: gp=  idlethreads= syscalltick=load64 failedxadd64 failedxchg64 failedmp.g0 stack [nil stackbase}\n\tsched={pc:, gp->status= pluginpath= : unknown pc  called from runtime: pid=tlsmaxrsasizeaccess denieduser canceledPKCS1WithSHA1ECDSAWithSHA1cipher_suitesCLIENT_RANDOMmaster secretkey expansioninvalid base dalTLDpSugct?3814697265625unknown errorname too long in host nameWINDOW_UPDATESTREAM_CLOSEDCONNECT_ERROR[FrameHeader unknown timersend_too_muchpath too longcrypto/subtlegocacheverifyhtml/templateinstallgorootinvalid ASN.1SHA256-RSAPSSSHA384-RSAPSSSHA512-RSAPSSemail addresstrailing dataSSL_CERT_FILEbad IV lengthMLKEM768-P256shared_secretinvalid UTF-8MarshalJSONTogzip, deflateaccept-rangesauthorizationcache-controlcontent-rangeif-none-matchlast-modifiedempty integerunsupported: HMAC-SHA2-256#failfipscastHKDF-SHA2-256carrier_epochsadaptive_queueContent-Lengthattached_total: extra text: /etc/protocolsinternal errorunknown mode: invalid methodPRI * HTTP/2.0Not Acceptableno such deviceis a directorytext file busyfile too largetoo many linkslevel 3 haltedlevel 2 haltedprotocol errortoo many userswindow changedprefix length invalid Prefixunexpected EOF.WithDeadline(userArenaStateGC (dedicated)read mem statsupdatemaxprocsgcst..." /* TRUNCATED STRING LITERAL */
                );
      ~r0_02 = &DAT_00a8a958;
      *extraout_RAX_54 = &DAT_00a8a958;
      puVar12 = extraout_RAX_54;
      if (runtime_writeBarrier._0_4_ != 0) {
        runtime_gcWriteBarrier2();
        *extraout_R11_17 = local_18;
        extraout_R11_17[1] = extraout_RCX_11;
        puVar12 = extraout_RAX_55;
        ~r0_02 = extraout_RCX_11;
      }
      puVar12[1] = local_18;
      if (pmStack0000000000000008->bulkCarriers == 2) {
        runtime_convTnoptr((internal_abi_Type *)&DAT_00a5f040,pmStack0000000000000008->active,~r0_02
                          );
        local_18 = extraout_RAX_56;
        runtime_mapassign_faststr
                  ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
                   (string)in_stack_fffffffffffffec8,&DAT_0075d2d8);
        *extraout_RAX_57 = &DAT_00a5f040;
        puVar12 = extraout_RAX_57;
        if (runtime_writeBarrier._0_4_ != 0) {
          uVar3 = extraout_RAX_57[1];
          runtime_gcWriteBarrier2();
          *extraout_R11_18 = local_18;
          extraout_R11_18[1] = uVar3;
          puVar12 = extraout_RAX_58;
        }
        puVar12[1] = local_18;
        runtime_mapassign_faststr
                  ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
                   (string)in_stack_fffffffffffffec8,
                   "carrier_slotsgo_heap_bytesgo_goroutinesnot available/etc/zoneinfoparsing time  out of rangeunknown unit  is too largeUsage of %s:\n (default %q) (default %v)lame referral/etc/servicesAuthorizationCache-ControlLast-ModifiedContent-RangeAccept-RangesIf-None-MatchReset ContentLoop Detectedlevel 3 resetexchange fulltimer expiredsrmount errorpower failurewakeableSleepprofMemActiveprofMemFuturetraceStackTabexecRInternaltestRInternalGC sweep waitsynctest.WaitSIGQUIT: quitSIGKILL: killout of memory is nil, not value method heap metadata span.base()=bad flushGen created at: \n, not pointer != sweepgen  MB globals,  work.nproc=  nStackRoots= flushedWork double unlock s.spanclass=GC span queue MB) workers=min too large-byte block (runtime: val=runtime: seq= failed with timer_settimefatal error: runtime: gp=  idlethreads= syscalltick=load64 failedxadd64 failedxchg64 failedmp.g0 stack [nil stackbase}\n\tsched={pc:, gp->status= pluginpath= : unknown pc  called from runtime: pid=tlsmaxrsasizeaccess denieduser canceledPKCS1WithSHA1ECDSAWithSHA1cipher_suitesCLIENT_RANDOMmaster secretkey expansioninvalid base dalTLDpSugct?3814697265625unknown errorname too long in host nameWINDOW_UPDATESTREAM_CLOSEDCONNECT_ERROR[FrameHeader unknown timersend_too_muchpath too longcrypto/subtlegocacheverifyhtml/templateinstallgorootinvalid ASN.1SHA256-RSAPSSSHA384-RSAPSSSHA512-RSAPSSemail addresstrailing dataSSL_CERT_FILEbad IV lengthMLKEM768-P256shared_secretinvalid UTF-8MarshalJSONTogzip, deflateaccept-rangesauthorizationcache-controlcontent-rangeif-none-matchlast-modifiedempty integerunsupported: HMAC-SHA2-256#failfipscastHKDF-SHA2-256carrier_epochsadaptive_queueContent-Lengthattached_total: extra text: /etc/protocolsinternal errorunknown mode: invalid methodPRI * HTTP/2.0Not Acceptableno such deviceis a directorytext file busyfile too largetoo many linkslevel 3 haltedlevel 2 haltedprotocol errortoo many userswindow changedprefix length invalid Prefixunexpected EOF.WithDeadline(userArenaStateGC (dedicated)read mem statsupdatemaxprocsgcstoptheworldpro..." /* TRUNCATED STRING LITERAL */
                  );
        *extraout_RAX_59 = &DAT_00a5f2c8;
        puVar12 = extraout_RAX_59;
        if (runtime_writeBarrier._0_4_ != 0) {
          runtime_gcWriteBarrier1();
          *extraout_R11_19 = extraout_RCX_12;
          puVar12 = extraout_RAX_60;
        }
        puVar12[1] = &PTR_s_bulk0bulk1<nil>MarchAprilmonthLo_0075b1fd_0x222_00782710;
        runtime_convTnoptr((internal_abi_Type *)&DAT_00a5f3a0,pmStack0000000000000008->generation,
                           &PTR_s_bulk0bulk1<nil>MarchAprilmonthLo_0075b1fd_0x222_00782710);
        local_18 = extraout_RAX_61;
        runtime_mapassign_faststr
                  ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
                   (string)in_stack_fffffffffffffec8,
                   "carrier_epochsadaptive_queueContent-Lengthattached_total: extra text: /etc/protocolsinternal errorunknown mode: invalid methodPRI * HTTP/2.0Not Acceptableno such deviceis a directorytext file busyfile too largetoo many linkslevel 3 haltedlevel 2 haltedprotocol errortoo many userswindow changedprefix length invalid Prefixunexpected EOF.WithDeadline(userArenaStateGC (dedicated)read mem statsupdatemaxprocsgcstoptheworldprofstackdepthtraceallocfreeGC assist waitfinalizer waitsync.Cond.WaitSIGABRT: aborts.allocCount= Value of type runtime: mmap(nil elem type! to finalizer  finalizers + GC worker initruntime: full=runtime: want=scan: class L MB; allocated allspans arrayscavenge indexno deferreturnbad restart PC, called from\n-thread limit\nstopm spinningruntime: p id  nmidlelocked= needspinning= schedticks=[ randinit twicestore64 failedsemaRoot queuebad allocCountbad span statestack overflow untyped args  out of range no module data in goroutine runtime: goid=bad record MACinvalid syntaxunsafe.Pointer on zero Valueunknown method1907348632812595367431640625RCodeNameErrorResourceHeaderunreachable:  Accept-CharsetDkim-SignaturePROTOCOL_ERRORINTERNAL_ERRORREFUSED_STREAMMAX_FRAME_SIZEfirst_settingsping_on_streamtrailers_boguscontent-lengthREQUEST_METHODmalformed filesyscall failedcrypto/fips140mime/multipartx509sha256skidasynctimerchanzero parameter/etc/ssl/certsMLKEM1024-P384surrogate pairunknown optionneed more dataaccept-charsetdata truncatedunknown dsbytelistener failedcollector_errorwritten_packetsflow_lane_dropsflow_queue_peak: cannot parse ,M3.2.0,M11.1.0missing addressunknown networkPartial ContentRequest TimeoutLength RequiredNot ImplementedGateway Timeoutunexpected typebad trailer keyAccept-Encodingnegative offsetnot a directorycopy_file_range/proc/self/mapsno such processadvertise errornetwork is downno medium foundkey has expiredbad system callcomputeMaxProcsupdateMaxProcsGallocmRInternalGC (fractional)write heap dumpasyncpreemptoffcheckfinalizerstracebacklabelsforce gc (idle)sync.Mutex.Lockruntime.Goschedmalloc d..." /* TRUNCATED STRING LITERAL */
                  );
        *extraout_RAX_62 = &DAT_00a5f3a0;
        puVar12 = extraout_RAX_62;
        if (runtime_writeBarrier._0_4_ != 0) {
          runtime_gcWriteBarrier2();
          *extraout_R11_20 = local_18;
          extraout_R11_20[1] = extraout_RCX_13;
          puVar12 = extraout_RAX_63;
        }
        puVar12[1] = local_18;
        runtime_convTnoptr((internal_abi_Type *)&DAT_00a5f160,
                           pmStack0000000000000008->queue->slotBytes,pmStack0000000000000008);
        local_18 = extraout_RAX_64;
        runtime_mapassign_faststr
                  ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
                   (string)in_stack_fffffffffffffec8,&DAT_0076023c);
        *extraout_RAX_65 = &DAT_00a5f160;
        puVar12 = extraout_RAX_65;
        if (runtime_writeBarrier._0_4_ != 0) {
          runtime_gcWriteBarrier2();
          *extraout_R11_21 = local_18;
          extraout_R11_21[1] = extraout_RCX_14;
          puVar12 = extraout_RAX_66;
        }
        puVar12[1] = local_18;
        runtime_convTnoptr((internal_abi_Type *)&DAT_00a5f3a0,
                           pmStack0000000000000008->queue->slotDrops,pmStack0000000000000008);
        local_18 = extraout_RAX_67;
        runtime_mapassign_faststr
                  ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
                   (string)in_stack_fffffffffffffec8,&DAT_0076024f);
        piVar8 = (internal_abi_Type *)&DAT_00a5f3a0;
        *extraout_RAX_68 = &DAT_00a5f3a0;
        puVar12 = extraout_RAX_68;
        if (runtime_writeBarrier._0_4_ != 0) {
          uVar3 = extraout_RAX_68[1];
          runtime_gcWriteBarrier2();
          *extraout_R11_22 = local_18;
          extraout_R11_22[1] = uVar3;
          puVar12 = extraout_RAX_69;
          piVar8 = extraout_RCX_15;
        }
        puVar12[1] = local_18;
        local_e8 = pmStack0000000000000008->sendStats[0].Bytes;
        uStack_e0 = pmStack0000000000000008->sendStats[1].Bytes;
        local_d8 = pmStack0000000000000008->sendStats[2].Bytes;
        runtime_convTnoptr(piVar8,&local_e8,piVar8);
        local_18 = extraout_RAX_70;
        runtime_mapassign_faststr
                  ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
                   (string)in_stack_fffffffffffffec8,
                   "carrier_sent_bytesinvalid shape ratepage exceeds boundactive_connectionscannot be negativereflect.Value.Uint: day out of rangeTime.MarshalJSON: Time.MarshalText: unknown time zone value out of rangeflag %q contains =flag redefined: %sserver misbehavinginvalid IP address/etc/nsswitch.confinvalid criteria: Proxy-Authenticate404 page not foundconnection refusedTemporary RedirectPermanent RedirectMethod Not AllowedExpectation Failedbad Content-Lengthinput/output errorno child processesfile name too longno locks availableidentifier removedmultihop attemptedRFS specific errorstreams pipe erroroperation canceledsegmentation faultunable to parse IPnetip.ParsePrefix(context.Backgroundadaptivestackstartdontfreezetheworldtraceadvanceperiodtracebackancestorsgarbage collectionsync.RWMutex.RLockGC worker (active)stopping the worldwait until GC endssystem page size (  but memory size /gc/pauses:seconds because dotdotdotruntime: npages = invalid skip valueruntime: range = {runtime: released=index out of rangeruntime:   gp: gp=runtime: getg:  g=forEachP: not done in async preempt\ninstruction bytes:mp.gsignal stack [bad manualFreeListruntime: textAddr  frames elided...\n, locked to thread, synctest bubble bufio: buffer fullunexpected messageexport restrictionat start of stringafter object valuein numeric literalreflect.Value.Elemreflect.Value.Typereflect: Zero(nil)298023223876953125RCodeServerFailureuse of closed fileinvalid character invalid IP-literalapplication/x-gzipFLOW_CONTROL_ERRORframe_goaway_shortUNKNOWN_SETTING_%dconnection is idleunexpected type %Ttrailers_not_endedtrailers_too_large/cpu.cfs_quota_us"
                  );
        piVar8 = (internal_abi_Type *)&DAT_00a5f3a0;
        *extraout_RAX_71 = &DAT_00a5f3a0;
        puVar12 = extraout_RAX_71;
        if (runtime_writeBarrier._0_4_ != 0) {
          uVar3 = extraout_RAX_71[1];
          runtime_gcWriteBarrier2();
          *extraout_R11_23 = local_18;
          extraout_R11_23[1] = uVar3;
          puVar12 = extraout_RAX_72;
          piVar8 = extraout_RCX_16;
        }
        puVar12[1] = local_18;
        runtime_convTnoptr(piVar8,pmStack0000000000000008->carrierReceivedBytes,piVar8);
        local_18 = extraout_RAX_73;
        runtime_mapassign_faststr
                  ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
                   (string)in_stack_fffffffffffffec8,&DAT_00761a9f);
        piVar8 = (internal_abi_Type *)&DAT_00a5f3a0;
        *extraout_RAX_74 = &DAT_00a5f3a0;
        puVar12 = extraout_RAX_74;
        if (runtime_writeBarrier._0_4_ != 0) {
          uVar3 = extraout_RAX_74[1];
          runtime_gcWriteBarrier2();
          *extraout_R11_24 = local_18;
          extraout_R11_24[1] = uVar3;
          puVar12 = extraout_RAX_75;
          piVar8 = extraout_RCX_17;
        }
        puVar12[1] = local_18;
        runtime_convTnoptr(piVar8,pmStack0000000000000008->carrierReceivedValidatedBytes,piVar8);
        local_18 = extraout_RAX_76;
        runtime_mapassign_faststr
                  ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
                   (string)in_stack_fffffffffffffec8,&DAT_007674ed);
        piVar8 = (internal_abi_Type *)&DAT_00a5f3a0;
        *extraout_RAX_77 = &DAT_00a5f3a0;
        puVar12 = extraout_RAX_77;
        if (runtime_writeBarrier._0_4_ != 0) {
          uVar3 = extraout_RAX_77[1];
          runtime_gcWriteBarrier2();
          *extraout_R11_25 = local_18;
          extraout_R11_25[1] = uVar3;
          puVar12 = extraout_RAX_78;
          piVar8 = extraout_RCX_18;
        }
        puVar12[1] = local_18;
        runtime_convTnoptr(piVar8,pmStack0000000000000008->carrierDiscardedPackets,piVar8);
        local_18 = extraout_RAX_79;
        runtime_mapassign_faststr
                  ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
                   (string)in_stack_fffffffffffffec8,&DAT_0076346b);
        *extraout_RAX_80 = &DAT_00a5f3a0;
        puVar12 = extraout_RAX_80;
        if (runtime_writeBarrier._0_4_ != 0) {
          runtime_gcWriteBarrier2();
          *extraout_R11_26 = local_18;
          extraout_R11_26[1] = extraout_RCX_19;
          puVar12 = extraout_RAX_81;
        }
        puVar12[1] = local_18;
        pmVar4 = pmStack0000000000000008->queue;
        local_100 = pmVar4->order[0].len;
        local_f8 = pmVar4->order[1].len;
        local_f0 = (void *)pmVar4->order[2].len;
        runtime_convTnoptr((internal_abi_Type *)&DAT_00a5f160,&local_100,local_f0);
        local_18 = extraout_RAX_82;
        runtime_mapassign_faststr
                  ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
                   (string)in_stack_fffffffffffffec8,&DAT_00760262);
        extraout_RAX_83->used = (uint64)&DAT_00a5f160;
        piVar6 = extraout_RAX_83;
        if (runtime_writeBarrier._0_4_ != 0) {
          runtime_gcWriteBarrier2();
          *extraout_R11_27 = local_18;
          extraout_R11_27[1] = extraout_RCX_20;
          piVar6 = extraout_RAX_84;
        }
        piVar6->seed = local_18;
        runtime_makemap_small(piVar6);
        local_c8 = (func________uint8__error_ **)(pmStack0000000000000008->inboundCarriers).drops;
        local_30 = m;
        runtime_mapassign_faststr
                  ((internal_abi_MapType *)&DAT_00a6b890,m,(string)in_stack_fffffffffffffec8,
                   &DAT_0075b93c);
        *extraout_RAX_85 = (uint64)local_c8;
        local_c8 = (func________uint8__error_ **)(pmStack0000000000000008->outboundCarriers).drops;
        runtime_mapassign_faststr
                  ((internal_abi_MapType *)&DAT_00a6b890,local_30,(string)in_stack_fffffffffffffec8,
                   &DAT_0075bd83);
        *extraout_RAX_86 = local_c8;
        runtime_mapassign_faststr
                  ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
                   (string)in_stack_fffffffffffffec8,&DAT_00764ea4);
        *extraout_RAX_87 = &DAT_00a6b890;
        puVar12 = extraout_RAX_87;
        if (runtime_writeBarrier._0_4_ != 0) {
          runtime_gcWriteBarrier2();
          *extraout_R11_28 = local_30;
          extraout_R11_28[1] = extraout_RCX_21;
          puVar12 = extraout_RAX_88;
        }
        puVar12[1] = local_30;
      }
      piVar5 = (pmStack0000000000000008->collectorError).tab;
      if (piVar5 != (internal_abi_ITab *)0x0) {
        pvVar7 = (void *)(*(code *)piVar5->Fun[0])((pmStack0000000000000008->collectorError).data);
        runtime_convTstring((string)in_stack_fffffffffffffec8,pvVar7);
        local_18 = extraout_RAX_89;
        runtime_mapassign_faststr
                  ((internal_abi_MapType *)&DAT_00a6b450,(internal_runtime_maps_Map *)local_b8,
                   (string)in_stack_fffffffffffffec8,
                   "collector_errorwritten_packetsflow_lane_dropsflow_queue_peak: cannot parse ,M3.2.0,M11.1.0missing addressunknown networkPartial ContentRequest TimeoutLength RequiredNot ImplementedGateway Timeoutunexpected typebad trailer keyAccept-Encodingnegative offsetnot a directorycopy_file_range/proc/self/mapsno such processadvertise errornetwork is downno medium foundkey has expiredbad system callcomputeMaxProcsupdateMaxProcsGallocmRInternalGC (fractional)write heap dumpasyncpreemptoffcheckfinalizerstracebacklabelsforce gc (idle)sync.Mutex.Lockruntime.Goschedmalloc deadlockruntime error: scan missed a gmisaligned maskruntime: min = runtime: inUse=runtime: max = requested skip=bad panic stackrecovery failedmorestack on g0stopm holding pstartm: m has ppreempt SPWRITEmissing mcache?ms: gomaxprocs=randinit missed]\n\tmorebuf={pc:: no frame (sp=runtime: frame ts set in timertraceback stuckunexpected kindrecord overflowbad certificatePKCS1WithSHA256PKCS1WithSHA384PKCS1WithSHA512ClientAuthType(extensions typeextensions dataunknown versionclient finishedserver finishedinvalid argSize<invalid Value>476837158203125invalid bitSizeinvalid pointerurlstrictcolonsAccept-LanguageX-Forwarded-For/etc/mime.typesapplication/pdfapplication/zipapplication/oggfont/collectionPRIORITY_UPDATEHalfClosedLocalnegative updatex-forwarded-forhttp2xconnect=1trailers_pseudobad_path_methodnot in a cgroupincomplete linejstmpllitinterptarinsecurepathx509usepolicieszipinsecurepathx509keypairleafinvalid integerkeyEnciphermentunsupported KEM0601021504Z0700escape sequenceJan _2 15:04:05accept-encodingaccept-languageinvalid booleannon-minimal tagunknown Go typeavx512vpopcntdqflow_queue_dropsflow_queue_bytesinvalid endpointinvalid listenercannot open page/proc/self/statm.native-status-*invalid v4 HELLOinvalid v5 HELLObinary.BigEndiantime: bad [0-9]*0123456789abcdefinvalid duration/etc/resolv.confhostLookupOrder=non-IPv4 addressnon-IPv6 addressunknown network no colon on linehttpcookiemaxnumContent-EncodingUnencryptedHTTP2Already ReportedMultiple ChoicesPayment Requir..." /* TRUNCATED STRING LITERAL */
                  );
        *extraout_RAX_90 = &DAT_00a8a718;
        puVar12 = extraout_RAX_90;
        if (runtime_writeBarrier._0_4_ != 0) {
          runtime_gcWriteBarrier2();
          *extraout_R11_29 = local_18;
          extraout_R11_29[1] = extraout_RCX_22;
          puVar12 = extraout_RAX_91;
        }
        puVar12[1] = local_18;
      }
      ~r0_local = local_b8;
      local_111 = 0;
      (*(code *)local_10->used)();
      return;
    }
    iVar11 = (pmStack0000000000000008->dropEvents).next -
             (pmStack0000000000000008->dropEvents).count;
    iVar1 = iVar10 + iVar11;
    uVar9 = (iVar1 - (((uint)(iVar11 + iVar10 + 0x20 >> 0x3f) >> 0x3b) + iVar1 + 0x20 &
                     0xffffffffffffffe0)) + 0x20;
    if (0x1f < uVar9) break;
    puVar12 = (undefined8 *)(iVar10 * 0x40 + (int)x);
    uVar3 = *(undefined8 *)((int)pmStack0000000000000008 + uVar9 * 0x40 + 0x19b8);
    *puVar12 = *(undefined8 *)((int)pmStack0000000000000008 + uVar9 * 0x40 + 0x19b0);
    puVar12[1] = uVar3;
    uVar3 = *(undefined8 *)((int)pmStack0000000000000008 + uVar9 * 0x40 + 0x19c8);
    puVar12[2] = *(undefined8 *)((int)pmStack0000000000000008 + uVar9 * 0x40 + 0x19c0);
    puVar12[3] = uVar3;
    uVar3 = *(undefined8 *)((int)pmStack0000000000000008 + uVar9 * 0x40 + 0x19d8);
    puVar12[4] = *(undefined8 *)((int)pmStack0000000000000008 + uVar9 * 0x40 + 0x19d0);
    puVar12[5] = uVar3;
    uVar3 = *(undefined8 *)((int)pmStack0000000000000008 + uVar9 * 0x40 + 0x19e8);
    puVar12[6] = *(undefined8 *)((int)pmStack0000000000000008 + uVar9 * 0x40 + 0x19e0);
    puVar12[7] = uVar3;
    iVar10 = iVar10 + 1;
  }
  runtime_panicBounds();
  runtime_deferreturn();
  return;
}

