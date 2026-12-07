// rea decompile_all
// name: main.(*PoolRouter).Snapshot
// address: 0x6d54e0
// body: available
// range: 0x6d54e0-0x6d5ef2 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


void main___PoolRouter__Snapshot(main_PoolRouter *p,map_string_interface___ ~r0)

{
  sdword *psVar1;
  sdword sVar2;
  int *piVar3;
  code *pcVar4;
  undefined8 uVar5;
  undefined8 extraout_RAX;
  undefined8 extraout_RAX_00;
  undefined8 extraout_RAX_01;
  undefined8 extraout_RAX_02;
  undefined8 extraout_RAX_03;
  undefined8 extraout_RAX_04;
  internal_runtime_maps_Map *~r0_00;
  internal_runtime_maps_Map *m;
  undefined8 *extraout_RAX_05;
  undefined8 *extraout_RAX_06;
  undefined8 extraout_RAX_07;
  undefined8 *extraout_RAX_08;
  undefined8 *extraout_RAX_09;
  undefined8 *extraout_RAX_10;
  undefined8 *extraout_RAX_11;
  void *pvVar6;
  undefined8 extraout_RAX_12;
  undefined8 *extraout_RAX_13;
  undefined8 *extraout_RAX_14;
  undefined8 extraout_RAX_15;
  undefined8 *extraout_RAX_16;
  undefined8 *extraout_RAX_17;
  undefined8 *extraout_RAX_18;
  undefined8 *extraout_RAX_19;
  undefined8 extraout_RAX_20;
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
  undefined8 extraout_RAX_35;
  undefined8 *extraout_RAX_36;
  undefined8 *extraout_RAX_37;
  undefined8 extraout_RAX_38;
  undefined8 *extraout_RAX_39;
  undefined8 *extraout_RAX_40;
  undefined8 extraout_RAX_41;
  undefined8 *extraout_RAX_42;
  undefined8 *extraout_RAX_43;
  undefined8 extraout_RAX_44;
  undefined8 *extraout_RAX_45;
  undefined8 *extraout_RAX_46;
  undefined8 *puVar7;
  main_PoolRouter *extraout_RAX_47;
  undefined8 extraout_RCX;
  uint uVar8;
  undefined8 extraout_RCX_00;
  undefined8 extraout_RCX_01;
  undefined8 extraout_RCX_02;
  undefined8 extraout_RCX_03;
  int iVar9;
  undefined8 uVar10;
  void *extraout_RBX;
  void *extraout_RBX_00;
  int iVar11;
  void *extraout_RBX_01;
  void *extraout_RBX_02;
  void *extraout_RBX_03;
  void *extraout_RBX_04;
  void *extraout_RBX_05;
  void *extraout_RBX_06;
  undefined1 *puVar12;
  undefined1 *unaff_RBP;
  undefined1 *puVar13;
  undefined8 extraout_RSI;
  int iVar14;
  undefined8 extraout_RSI_00;
  char cVar15;
  void *in_RDI;
  void *~r0_01;
  void *~r0_02;
  void *~r0_03;
  void *~r0_04;
  void *~r0_05;
  void *~r0_06;
  void *extraout_RDI;
  int iVar16;
  uint uVar17;
  int iVar18;
  undefined8 *extraout_R11;
  undefined8 *extraout_R11_00;
  undefined8 *extraout_R11_01;
  undefined8 *extraout_R11_02;
  int iVar19;
  undefined8 *extraout_R11_03;
  undefined8 *extraout_R11_04;
  undefined8 *extraout_R11_05;
  undefined8 *extraout_R11_06;
  undefined8 *extraout_R11_07;
  undefined8 *extraout_R11_08;
  undefined8 *extraout_R11_09;
  undefined8 *extraout_R11_10;
  undefined8 *extraout_R11_11;
  undefined8 *extraout_R11_12;
  undefined8 *extraout_R11_13;
  int iVar20;
  int iVar21;
  int unaff_R14;
  int iVar22;
  bool bVar23;
  int active_len;
  
  do {
                    /* Unresolved local var: map[string]interface_{} result@[???]
                       Unresolved local var: uint64 read@[???]
                       Unresolved local var: uint64 totalDrops@[???]
                       Unresolved local var: uint64 written@[???]
                       Unresolved local var: bool connected@[???]
                       Unresolved local var: []bool active@[???]
                       Unresolved local var: []uint64 epochs@[???]
                       Unresolved local var: []int queued@[???]
                       Unresolved local var: []uint64 sent@[???]
                       Unresolved local var: []uint64 received@[???]
                       Unresolved local var: []uint64 drops@[???]
                       Unresolved local var: []int flows@[???] */
    puVar12 = (undefined1 *)register0x00000020;
    puVar13 = unaff_RBP;
    if (*(undefined1 **)(unaff_R14 + 0x10) < (undefined1 *)((int)register0x00000020 + -0x50)) {
      puVar13 = (undefined1 *)((int)register0x00000020 + -8);
      *(undefined1 **)((int)register0x00000020 + -8) = unaff_RBP;
                    /* Unresolved local var: main.Router * r@[???]
                       Unresolved local var: int i@[???] */
      *(main_PoolRouter **)((int)register0x00000020 + 8) = p;
      iVar14 = (p->children).len;
      *(int *)((int)register0x00000020 + -0x88) = iVar14;
      *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d551a;
      runtime_makeslice((internal_abi_Type *)&DAT_00a8ab18,iVar14,iVar14,in_RDI);
      *(undefined8 *)((int)register0x00000020 + -0x10) = extraout_RAX;
      *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5536;
      runtime_makeslice((internal_abi_Type *)&DAT_00a8a918,*(int *)((int)register0x00000020 + -0x88)
                        ,*(int *)((int)register0x00000020 + -0x88),~r0_01);
      *(undefined8 *)((int)register0x00000020 + -0x18) = extraout_RAX_00;
      *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5552;
      runtime_makeslice((internal_abi_Type *)&DAT_00a8a958,*(int *)((int)register0x00000020 + -0x88)
                        ,*(int *)((int)register0x00000020 + -0x88),~r0_02);
      *(undefined8 *)((int)register0x00000020 + -0x20) = extraout_RAX_01;
      *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d556e;
      runtime_makeslice((internal_abi_Type *)&DAT_00a8a918,*(int *)((int)register0x00000020 + -0x88)
                        ,*(int *)((int)register0x00000020 + -0x88),~r0_03);
      *(undefined8 *)((int)register0x00000020 + -0x28) = extraout_RAX_02;
      *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d558a;
      runtime_makeslice((internal_abi_Type *)&DAT_00a8a918,*(int *)((int)register0x00000020 + -0x88)
                        ,*(int *)((int)register0x00000020 + -0x88),~r0_04);
      *(undefined8 *)((int)register0x00000020 + -0x30) = extraout_RAX_03;
      *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d55a6;
      runtime_makeslice((internal_abi_Type *)&DAT_00a8a918,*(int *)((int)register0x00000020 + -0x88)
                        ,*(int *)((int)register0x00000020 + -0x88),~r0_05);
      *(undefined8 *)((int)register0x00000020 + -0x38) = extraout_RAX_04;
      *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d55c5;
      runtime_makeslice((internal_abi_Type *)&DAT_00a8a958,*(int *)((int)register0x00000020 + -0x88)
                        ,*(int *)((int)register0x00000020 + -0x88),~r0_06);
      *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x40) = ~r0_00;
      *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d55d2;
      runtime_makemap_small(~r0_00);
      *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x70) = m;
      *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d55f2;
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6b450,m,
                 *(string *)((int)register0x00000020 + -0xd0),
                 "pool_modeconnectedpriority_127.0.0.1:protocolnative_gointerfacerate_mbpsrss_bytesBigEndianWednesdaySeptemberlocaltimefiles,dnsdns,filesipv6-icmpattempts:net/http.HTTP/1.1 HTTP/1.0 <a href=\"See OtherUse ProxyForbiddenNot FoundToo Earlycontinuedinterruptbus errortimerSendpollCachetypelinksprofBlockstackpoolhchanLeafwbufSpansxRegAllocspanSPMCsGC (idle)mSpanDeadinittracescavtracepanicwaitchan sendpreemptedcoroutinesignal 32signal 33signal 34signal 35signal 36signal 37signal 38signal 39signal 40signal 41signal 42signal 43signal 44signal 45signal 46signal 47signal 48signal 49signal 50signal 51signal 52signal 53signal 54signal 55signal 56signal 57signal 58signal 59signal 60signal 61signal 62signal 63signal 64copystackLINUX_2.6finalizer ms cpu,  (forced) wbuf1.n= wbuf2.n= s.limit= s.state= B work ( B exp.)  marked   unmarked in use)\n, size = bad prune, tail = newosprocrecover:  not in [ , goid= ctxt != 0, oldval=, newval= threads=: status= blocked= lockedg=atomicor8 runtime= sigcode= m->curg=(unknown)total < 0traceback (leaked)(durable)} stack=[ gp.goid= lockedm=ML-DSA-44ML-DSA-65ML-DSA-87%s %x %x\nMLKEM1024config_idHandshakein number of type ParseBoolParseUintInheritedcomplex64invalid nreflect: funcargs(bad indirInterfacepclmulqdqrwxrwxrwx244140625ClassINETAuthorityquestions%s %q: %sempty urlimage/bmpimage/gifvideo/mp4image/pngvideo/avifont/woffforwarded[%v = %d]data_flowauthority/cpu.max"
                );
      *extraout_RAX_05 = &DAT_00a8ab18;
      puVar7 = extraout_RAX_05;
      pvVar6 = extraout_RBX;
      if (runtime_writeBarrier._0_4_ != 0) {
        *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d560e;
        runtime_gcWriteBarrier1();
        *extraout_R11 = extraout_RCX;
        puVar7 = extraout_RAX_06;
        pvVar6 = extraout_RBX_00;
      }
      puVar7[1] = 0x78d3c8;
      *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5626;
      runtime_convT64(*(uint64 *)((int)register0x00000020 + -0x88),pvVar6);
      *(undefined8 *)((int)register0x00000020 + -0x48) = extraout_RAX_07;
      *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d564b;
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6b450,
                 *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x70),
                 *(string *)((int)register0x00000020 + -0xd0),&DAT_0075cd37);
      *extraout_RAX_08 = &DAT_00a8a958;
      if (runtime_writeBarrier._0_4_ == 0) {
        uVar10 = *(undefined8 *)((int)register0x00000020 + -0x48);
        puVar7 = extraout_RAX_08;
      }
      else {
        uVar5 = extraout_RAX_08[1];
        *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5671;
        runtime_gcWriteBarrier2();
        uVar10 = *(undefined8 *)((int)register0x00000020 + -0x48);
        *extraout_R11_00 = uVar10;
        extraout_R11_00[1] = uVar5;
        puVar7 = extraout_RAX_09;
      }
      puVar7[1] = uVar10;
      *(undefined8 *)((int)register0x00000020 + -0x78) =
           *(undefined8 *)(*(int *)((int)register0x00000020 + 8) + 0x68);
      *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d56b2;
      runtime_mapassign_faststr
                ((internal_abi_MapType *)&DAT_00a6b450,
                 *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x70),
                 *(string *)((int)register0x00000020 + -0xd0),
                 "native_tun_read_batchpriority_queue_age_msinvalid carrier countinvalid carrier tuplereflect.Value.Complextime zone offset hourunsupported operationflag %q begins with -%s flag redefined: %ssingle-request-reopenparsenetlinkrouteattrfeature not supportedtoo many Host headersmalformed Host header%03d status code %d\r\nPrecondition RequiredInternal Server Errorblock device requiredread-only file systempackage not installedlink has been severedstate not recoverabletrace/breakpoint trapuser defined signal 1user defined signal 2virtual timer expiredIPv4 address too longunexpected slice sizekey is not comparablenegative shift amountdataindependenttimingsystem goroutine wait/gc/heap/allocs:bytesruntime: work.nwait=  previous allocCount=, levelBits[level] = runtime: searchIdx = profiler hash bucketsruntime: mappedReady=runtime: totalMapped=defer on system stackpanic on system stackasync stack too large_cgo_unsetenv missingstartm: m is spinningstartlockedm: m has pfindRunnable: wrong ppreempt at unknown pcreleasep: invalid argcheckdead: runnable g from outside bubble\nruntime: newstack at runtime: newstack sp=runtime: confused by timer data corruptionbufio: negative countdecompression failureunsupported extensiontls: KeyLogWriter: %wMLDSA44MLDSA65MLDSA87cipher_suites aead_id of unexported methodunexpected value stepreflect.Value.SetZeroreflect.Value.Pointerreflect.Value.SetUintreflectlite.Value.Lenbad type in compare: 186264514923095703125931322574615478515625NO_RFC7540_PRIORITIESUNKNOWN_FRAME_TYPE_%dframe_ping_has_streamover_max_streams_racetoo_many_early_resetsconcurrent map writes/proc/self/mountinfo"
                );
      *extraout_RAX_10 = &DAT_00a8ab18;
      iVar14 = *(int *)((int)register0x00000020 + -0x78);
      puVar7 = extraout_RAX_10;
      if (runtime_writeBarrier._0_4_ != 0) {
        *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d56e7;
        runtime_gcWriteBarrier1();
        *extraout_R11_01 = extraout_RSI;
        puVar7 = extraout_RAX_11;
      }
      puVar12 = (undefined1 *)((int)register0x00000020 + -0xd0);
      puVar7[1] = runtime_staticuint64s + (uint)(iVar14 != 0) * 8;
      iVar14 = *(int *)(*(int *)((int)register0x00000020 + 8) + 0x10);
      *(int *)((int)register0x00000020 + -0x50) = iVar14;
      iVar9 = *(int *)(*(int *)((int)register0x00000020 + 8) + 0x18);
      *(int *)((int)register0x00000020 + -0x80) = iVar9;
      uVar17 = 0;
      uVar8 = *(uint *)((int)register0x00000020 + -0x88);
      pvVar6 = *(void **)((int)register0x00000020 + -0x10);
      iVar18 = *(int *)((int)register0x00000020 + -0x18);
      iVar19 = *(int *)((int)register0x00000020 + -0x20);
      iVar20 = *(int *)((int)register0x00000020 + -0x28);
      iVar21 = *(int *)((int)register0x00000020 + -0x30);
      iVar22 = *(int *)((int)register0x00000020 + -0x38);
      iVar11 = *(int *)((int)register0x00000020 + -0x40);
      *(undefined8 *)((int)register0x00000020 + -0xa8) = 0;
      iVar16 = 0;
      *(undefined8 *)((int)register0x00000020 + -0x98) = 0;
      cVar15 = '\x01';
      while( true ) {
        *(char *)((int)register0x00000020 + -0xa9) = cVar15;
        *(int *)((int)register0x00000020 + -0xa0) = iVar16;
        if (iVar9 <= (int)uVar17) {
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5a17;
          runtime_convTslice(*(__uint8 *)((int)register0x00000020 + -0xd0),pvVar6);
          *(undefined8 *)((int)register0x00000020 + -0x10) = extraout_RAX_15;
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5a3c;
          runtime_mapassign_faststr
                    ((internal_abi_MapType *)&DAT_00a6b450,
                     *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x70),
                     *(string *)((int)register0x00000020 + -0xd0),&DAT_0075d2d8);
          *extraout_RAX_16 = &DAT_00a61350;
          *(undefined1 **)((int)register0x00000020 + -0x58) =
               runtime_staticuint64s + (uint)*(byte *)((int)register0x00000020 + -0xa9) * 8;
          if (runtime_writeBarrier._0_4_ == 0) {
            uVar10 = *(undefined8 *)((int)register0x00000020 + -0x10);
            puVar7 = extraout_RAX_16;
          }
          else {
            *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5a77;
            runtime_gcWriteBarrier2();
            uVar10 = *(undefined8 *)((int)register0x00000020 + -0x10);
            *extraout_R11_03 = uVar10;
            extraout_R11_03[1] = extraout_RSI_00;
            puVar7 = extraout_RAX_17;
          }
          puVar7[1] = uVar10;
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5aa7;
          runtime_mapassign_faststr
                    ((internal_abi_MapType *)&DAT_00a6b450,
                     *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x70),
                     *(string *)((int)register0x00000020 + -0xd0),
                     "connectedpriority_127.0.0.1:protocolnative_gointerfacerate_mbpsrss_bytesBigEndianWednesdaySeptemberlocaltimefiles,dnsdns,filesipv6-icmpattempts:net/http.HTTP/1.1 HTTP/1.0 <a href=\"See OtherUse ProxyForbiddenNot FoundToo Earlycontinuedinterruptbus errortimerSendpollCachetypelinksprofBlockstackpoolhchanLeafwbufSpansxRegAllocspanSPMCsGC (idle)mSpanDeadinittracescavtracepanicwaitchan sendpreemptedcoroutinesignal 32signal 33signal 34signal 35signal 36signal 37signal 38signal 39signal 40signal 41signal 42signal 43signal 44signal 45signal 46signal 47signal 48signal 49signal 50signal 51signal 52signal 53signal 54signal 55signal 56signal 57signal 58signal 59signal 60signal 61signal 62signal 63signal 64copystackLINUX_2.6finalizer ms cpu,  (forced) wbuf1.n= wbuf2.n= s.limit= s.state= B work ( B exp.)  marked   unmarked in use)\n, size = bad prune, tail = newosprocrecover:  not in [ , goid= ctxt != 0, oldval=, newval= threads=: status= blocked= lockedg=atomicor8 runtime= sigcode= m->curg=(unknown)total < 0traceback (leaked)(durable)} stack=[ gp.goid= lockedm=ML-DSA-44ML-DSA-65ML-DSA-87%s %x %x\nMLKEM1024config_idHandshakein number of type ParseBoolParseUintInheritedcomplex64invalid nreflect: funcargs(bad indirInterfacepclmulqdqrwxrwxrwx244140625ClassINETAuthorityquestions%s %q: %sempty urlimage/bmpimage/gifvideo/mp4image/pngvideo/avifont/woffforwarded[%v = %d]data_flowauthority/cpu.max"
                    );
          *extraout_RAX_18 = &DAT_00a8ab18;
          puVar7 = extraout_RAX_18;
          if (runtime_writeBarrier._0_4_ != 0) {
            uVar10 = extraout_RAX_18[1];
            *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5ac5;
            runtime_gcWriteBarrier1();
            *extraout_R11_04 = uVar10;
            puVar7 = extraout_RAX_19;
          }
          puVar7[1] = *(undefined8 *)((int)register0x00000020 + -0x58);
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5ae6;
          runtime_convTslice(*(__uint8 *)((int)register0x00000020 + -0xd0),
                             *(void **)((int)register0x00000020 + -0x18));
          *(undefined8 *)((int)register0x00000020 + -0x10) = extraout_RAX_20;
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5b0b;
          runtime_mapassign_faststr
                    ((internal_abi_MapType *)&DAT_00a6b450,
                     *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x70),
                     *(string *)((int)register0x00000020 + -0xd0),
                     "carrier_epochsadaptive_queueContent-Lengthattached_total: extra text: /etc/protocolsinternal errorunknown mode: invalid methodPRI * HTTP/2.0Not Acceptableno such deviceis a directorytext file busyfile too largetoo many linkslevel 3 haltedlevel 2 haltedprotocol errortoo many userswindow changedprefix length invalid Prefixunexpected EOF.WithDeadline(userArenaStateGC (dedicated)read mem statsupdatemaxprocsgcstoptheworldprofstackdepthtraceallocfreeGC assist waitfinalizer waitsync.Cond.WaitSIGABRT: aborts.allocCount= Value of type runtime: mmap(nil elem type! to finalizer  finalizers + GC worker initruntime: full=runtime: want=scan: class L MB; allocated allspans arrayscavenge indexno deferreturnbad restart PC, called from\n-thread limit\nstopm spinningruntime: p id  nmidlelocked= needspinning= schedticks=[ randinit twicestore64 failedsemaRoot queuebad allocCountbad span statestack overflow untyped args  out of range no module data in goroutine runtime: goid=bad record MACinvalid syntaxunsafe.Pointer on zero Valueunknown method1907348632812595367431640625RCodeNameErrorResourceHeaderunreachable:  Accept-CharsetDkim-SignaturePROTOCOL_ERRORINTERNAL_ERRORREFUSED_STREAMMAX_FRAME_SIZEfirst_settingsping_on_streamtrailers_boguscontent-lengthREQUEST_METHODmalformed filesyscall failedcrypto/fips140mime/multipartx509sha256skidasynctimerchanzero parameter/etc/ssl/certsMLKEM1024-P384surrogate pairunknown optionneed more dataaccept-charsetdata truncatedunknown dsbytelistener failedcollector_errorwritten_packetsflow_lane_dropsflow_queue_peak: cannot parse ,M3.2.0,M11.1.0missing addressunknown networkPartial ContentRequest TimeoutLength RequiredNot ImplementedGateway Timeoutunexpected typebad trailer keyAccept-Encodingnegative offsetnot a directorycopy_file_range/proc/self/mapsno such processadvertise errornetwork is downno medium foundkey has expiredbad system callcomputeMaxProcsupdateMaxProcsGallocmRInternalGC (fractional)write heap dumpasyncpreemptoffcheckfinalizerstracebacklabelsforce gc (idle)sync.Mutex.Lockruntime.Goschedmalloc d..." /* TRUNCATED STRING LITERAL */
                    );
          *extraout_RAX_21 = &DAT_00a63b20;
          if (runtime_writeBarrier._0_4_ == 0) {
            uVar10 = *(undefined8 *)((int)register0x00000020 + -0x10);
            puVar7 = extraout_RAX_21;
          }
          else {
            uVar5 = extraout_RAX_21[1];
            *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5b31;
            runtime_gcWriteBarrier2();
            uVar10 = *(undefined8 *)((int)register0x00000020 + -0x10);
            *extraout_R11_05 = uVar10;
            extraout_R11_05[1] = uVar5;
            puVar7 = extraout_RAX_22;
          }
          puVar7[1] = uVar10;
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5b59;
          runtime_convTslice(*(__uint8 *)((int)register0x00000020 + -0xd0),
                             *(void **)((int)register0x00000020 + -0x20));
          *(undefined8 *)((int)register0x00000020 + -0x10) = extraout_RAX_23;
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5b7e;
          runtime_mapassign_faststr
                    ((internal_abi_MapType *)&DAT_00a6b450,
                     *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x70),
                     *(string *)((int)register0x00000020 + -0xd0),&DAT_0076023c);
          *extraout_RAX_24 = &DAT_00a61a88;
          if (runtime_writeBarrier._0_4_ == 0) {
            uVar10 = *(undefined8 *)((int)register0x00000020 + -0x10);
            puVar7 = extraout_RAX_24;
          }
          else {
            uVar5 = extraout_RAX_24[1];
            *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5ba5;
            runtime_gcWriteBarrier2();
            uVar10 = *(undefined8 *)((int)register0x00000020 + -0x10);
            *extraout_R11_06 = uVar10;
            extraout_R11_06[1] = uVar5;
            puVar7 = extraout_RAX_25;
          }
          puVar7[1] = uVar10;
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5bcd;
          runtime_convTslice(*(__uint8 *)((int)register0x00000020 + -0xd0),
                             *(void **)((int)register0x00000020 + -0x38));
          *(undefined8 *)((int)register0x00000020 + -0x10) = extraout_RAX_26;
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5bf2;
          runtime_mapassign_faststr
                    ((internal_abi_MapType *)&DAT_00a6b450,
                     *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x70),
                     *(string *)((int)register0x00000020 + -0xd0),&DAT_0076024f);
          *extraout_RAX_27 = &DAT_00a63b20;
          if (runtime_writeBarrier._0_4_ == 0) {
            uVar10 = *(undefined8 *)((int)register0x00000020 + -0x10);
            puVar7 = extraout_RAX_27;
          }
          else {
            uVar5 = extraout_RAX_27[1];
            *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5c18;
            runtime_gcWriteBarrier2();
            uVar10 = *(undefined8 *)((int)register0x00000020 + -0x10);
            *extraout_R11_07 = uVar10;
            extraout_R11_07[1] = uVar5;
            puVar7 = extraout_RAX_28;
          }
          puVar7[1] = uVar10;
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5c45;
          runtime_convTslice(*(__uint8 *)((int)register0x00000020 + -0xd0),
                             *(void **)((int)register0x00000020 + -0x28));
          *(undefined8 *)((int)register0x00000020 + -0x10) = extraout_RAX_29;
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5c6a;
          runtime_mapassign_faststr
                    ((internal_abi_MapType *)&DAT_00a6b450,
                     *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x70),
                     *(string *)((int)register0x00000020 + -0xd0),
                     "carrier_sent_bytesinvalid shape ratepage exceeds boundactive_connectionscannot be negativereflect.Value.Uint: day out of rangeTime.MarshalJSON: Time.MarshalText: unknown time zone value out of rangeflag %q contains =flag redefined: %sserver misbehavinginvalid IP address/etc/nsswitch.confinvalid criteria: Proxy-Authenticate404 page not foundconnection refusedTemporary RedirectPermanent RedirectMethod Not AllowedExpectation Failedbad Content-Lengthinput/output errorno child processesfile name too longno locks availableidentifier removedmultihop attemptedRFS specific errorstreams pipe erroroperation canceledsegmentation faultunable to parse IPnetip.ParsePrefix(context.Backgroundadaptivestackstartdontfreezetheworldtraceadvanceperiodtracebackancestorsgarbage collectionsync.RWMutex.RLockGC worker (active)stopping the worldwait until GC endssystem page size (  but memory size /gc/pauses:seconds because dotdotdotruntime: npages = invalid skip valueruntime: range = {runtime: released=index out of rangeruntime:   gp: gp=runtime: getg:  g=forEachP: not done in async preempt\ninstruction bytes:mp.gsignal stack [bad manualFreeListruntime: textAddr  frames elided...\n, locked to thread, synctest bubble bufio: buffer fullunexpected messageexport restrictionat start of stringafter object valuein numeric literalreflect.Value.Elemreflect.Value.Typereflect: Zero(nil)298023223876953125RCodeServerFailureuse of closed fileinvalid character invalid IP-literalapplication/x-gzipFLOW_CONTROL_ERRORframe_goaway_shortUNKNOWN_SETTING_%dconnection is idleunexpected type %Ttrailers_not_endedtrailers_too_large/cpu.cfs_quota_us"
                    );
          *extraout_RAX_30 = &DAT_00a63b20;
          if (runtime_writeBarrier._0_4_ == 0) {
            uVar10 = *(undefined8 *)((int)register0x00000020 + -0x10);
            puVar7 = extraout_RAX_30;
          }
          else {
            uVar5 = extraout_RAX_30[1];
            *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5c90;
            runtime_gcWriteBarrier2();
            uVar10 = *(undefined8 *)((int)register0x00000020 + -0x10);
            *extraout_R11_08 = uVar10;
            extraout_R11_08[1] = uVar5;
            puVar7 = extraout_RAX_31;
          }
          puVar7[1] = uVar10;
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5cb8;
          runtime_convTslice(*(__uint8 *)((int)register0x00000020 + -0xd0),
                             *(void **)((int)register0x00000020 + -0x30));
          *(undefined8 *)((int)register0x00000020 + -0x10) = extraout_RAX_32;
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5cdd;
          runtime_mapassign_faststr
                    ((internal_abi_MapType *)&DAT_00a6b450,
                     *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x70),
                     *(string *)((int)register0x00000020 + -0xd0),&DAT_00761a9f);
          *extraout_RAX_33 = &DAT_00a63b20;
          if (runtime_writeBarrier._0_4_ == 0) {
            uVar10 = *(undefined8 *)((int)register0x00000020 + -0x10);
            puVar7 = extraout_RAX_33;
          }
          else {
            uVar5 = extraout_RAX_33[1];
            *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5d05;
            runtime_gcWriteBarrier2();
            uVar10 = *(undefined8 *)((int)register0x00000020 + -0x10);
            *extraout_R11_09 = uVar10;
            extraout_R11_09[1] = uVar5;
            puVar7 = extraout_RAX_34;
          }
          puVar7[1] = uVar10;
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5d2d;
          runtime_convTslice(*(__uint8 *)((int)register0x00000020 + -0xd0),
                             *(void **)((int)register0x00000020 + -0x40));
          *(undefined8 *)((int)register0x00000020 + -0x10) = extraout_RAX_35;
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5d52;
          runtime_mapassign_faststr
                    ((internal_abi_MapType *)&DAT_00a6b450,
                     *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x70),
                     *(string *)((int)register0x00000020 + -0xd0),&DAT_00760262);
          *extraout_RAX_36 = &DAT_00a61a88;
          if (runtime_writeBarrier._0_4_ == 0) {
            uVar10 = *(undefined8 *)((int)register0x00000020 + -0x10);
            puVar7 = extraout_RAX_36;
            pvVar6 = extraout_RBX_01;
          }
          else {
            *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5d78;
            runtime_gcWriteBarrier2();
            uVar10 = *(undefined8 *)((int)register0x00000020 + -0x10);
            *extraout_R11_10 = uVar10;
            extraout_R11_10[1] = extraout_RCX_00;
            puVar7 = extraout_RAX_37;
            pvVar6 = extraout_RBX_02;
          }
          puVar7[1] = uVar10;
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5d95;
          runtime_convT64(*(uint64 *)((int)register0x00000020 + -0x98),pvVar6);
          *(undefined8 *)((int)register0x00000020 + -0x10) = extraout_RAX_38;
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5dba;
          runtime_mapassign_faststr
                    ((internal_abi_MapType *)&DAT_00a6b450,
                     *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x70),
                     *(string *)((int)register0x00000020 + -0xd0),&DAT_0075d2e4);
          *extraout_RAX_39 = &DAT_00a8a918;
          if (runtime_writeBarrier._0_4_ == 0) {
            uVar10 = *(undefined8 *)((int)register0x00000020 + -0x10);
            puVar7 = extraout_RAX_39;
            pvVar6 = extraout_RBX_03;
          }
          else {
            *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5de5;
            runtime_gcWriteBarrier2();
            uVar10 = *(undefined8 *)((int)register0x00000020 + -0x10);
            *extraout_R11_11 = uVar10;
            extraout_R11_11[1] = extraout_RCX_01;
            puVar7 = extraout_RAX_40;
            pvVar6 = extraout_RBX_04;
          }
          puVar7[1] = uVar10;
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5e05;
          runtime_convT64(*(uint64 *)((int)register0x00000020 + -0xa8),pvVar6);
          *(undefined8 *)((int)register0x00000020 + -0x10) = extraout_RAX_41;
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5e2a;
          runtime_mapassign_faststr
                    ((internal_abi_MapType *)&DAT_00a6b450,
                     *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x70),
                     *(string *)((int)register0x00000020 + -0xd0),
                     "written_packetsflow_lane_dropsflow_queue_peak: cannot parse ,M3.2.0,M11.1.0missing addressunknown networkPartial ContentRequest TimeoutLength RequiredNot ImplementedGateway Timeoutunexpected typebad trailer keyAccept-Encodingnegative offsetnot a directorycopy_file_range/proc/self/mapsno such processadvertise errornetwork is downno medium foundkey has expiredbad system callcomputeMaxProcsupdateMaxProcsGallocmRInternalGC (fractional)write heap dumpasyncpreemptoffcheckfinalizerstracebacklabelsforce gc (idle)sync.Mutex.Lockruntime.Goschedmalloc deadlockruntime error: scan missed a gmisaligned maskruntime: min = runtime: inUse=runtime: max = requested skip=bad panic stackrecovery failedmorestack on g0stopm holding pstartm: m has ppreempt SPWRITEmissing mcache?ms: gomaxprocs=randinit missed]\n\tmorebuf={pc:: no frame (sp=runtime: frame ts set in timertraceback stuckunexpected kindrecord overflowbad certificatePKCS1WithSHA256PKCS1WithSHA384PKCS1WithSHA512ClientAuthType(extensions typeextensions dataunknown versionclient finishedserver finishedinvalid argSize<invalid Value>476837158203125invalid bitSizeinvalid pointerurlstrictcolonsAccept-LanguageX-Forwarded-For/etc/mime.typesapplication/pdfapplication/zipapplication/oggfont/collectionPRIORITY_UPDATEHalfClosedLocalnegative updatex-forwarded-forhttp2xconnect=1trailers_pseudobad_path_methodnot in a cgroupincomplete linejstmpllitinterptarinsecurepathx509usepolicieszipinsecurepathx509keypairleafinvalid integerkeyEnciphermentunsupported KEM0601021504Z0700escape sequenceJan _2 15:04:05accept-encodingaccept-languageinvalid booleannon-minimal tagunknown Go typeavx512vpopcntdqflow_queue_dropsflow_queue_bytesinvalid endpointinvalid listenercannot open page/proc/self/statm.native-status-*invalid v4 HELLOinvalid v5 HELLObinary.BigEndiantime: bad [0-9]*0123456789abcdefinvalid duration/etc/resolv.confhostLookupOrder=non-IPv4 addressnon-IPv6 addressunknown network no colon on linehttpcookiemaxnumContent-EncodingUnencryptedHTTP2Already ReportedMultiple ChoicesPayment RequiredUpgrade Requi..." /* TRUNCATED STRING LITERAL */
                    );
          *extraout_RAX_42 = &DAT_00a8a918;
          if (runtime_writeBarrier._0_4_ == 0) {
            uVar10 = *(undefined8 *)((int)register0x00000020 + -0x10);
            puVar7 = extraout_RAX_42;
            pvVar6 = extraout_RBX_05;
          }
          else {
            *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5e50;
            runtime_gcWriteBarrier2();
            uVar10 = *(undefined8 *)((int)register0x00000020 + -0x10);
            *extraout_R11_12 = uVar10;
            extraout_R11_12[1] = extraout_RCX_02;
            puVar7 = extraout_RAX_43;
            pvVar6 = extraout_RBX_06;
          }
          puVar7[1] = uVar10;
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5e6d;
          runtime_convT64(*(uint64 *)((int)register0x00000020 + -0xa0),pvVar6);
          *(undefined8 *)((int)register0x00000020 + -0x10) = extraout_RAX_44;
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5e92;
          runtime_mapassign_faststr
                    ((internal_abi_MapType *)&DAT_00a6b450,
                     *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x70),
                     *(string *)((int)register0x00000020 + -0xd0),&DAT_0075cd42);
          *extraout_RAX_45 = &DAT_00a8a918;
          if (runtime_writeBarrier._0_4_ == 0) {
            uVar10 = *(undefined8 *)((int)register0x00000020 + -0x10);
            puVar7 = extraout_RAX_45;
          }
          else {
            *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5eb8;
            runtime_gcWriteBarrier2();
            uVar10 = *(undefined8 *)((int)register0x00000020 + -0x10);
            *extraout_R11_13 = uVar10;
            extraout_R11_13[1] = extraout_RCX_03;
            puVar7 = extraout_RAX_46;
          }
          puVar7[1] = uVar10;
          return;
        }
        *(uint *)((int)register0x00000020 + -0x90) = uVar17;
        iVar14 = *(int *)(iVar14 + uVar17 * 8);
        *(int *)((int)register0x00000020 + -0x68) = iVar14;
        *(int *)((int)register0x00000020 + -0x60) = iVar14 + 0x40;
        LOCK();
        bVar23 = *(sdword *)(iVar14 + 0x40) == 0;
        if (bVar23) {
          *(sdword *)(iVar14 + 0x40) = 1;
        }
        UNLOCK();
        if (!bVar23) {
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d57dd;
          internal_sync___Mutex__lockSlow
                    (*(internal_sync_Mutex **)((int)register0x00000020 + -0x60));
          uVar8 = *(uint *)((int)register0x00000020 + -0x88);
          iVar11 = *(int *)((int)register0x00000020 + -0x40);
          iVar14 = *(int *)((int)register0x00000020 + -0x68);
          cVar15 = *(char *)((int)register0x00000020 + -0xa9);
          iVar16 = *(int *)((int)register0x00000020 + -0xa0);
          uVar17 = *(uint *)((int)register0x00000020 + -0x90);
          iVar18 = *(int *)((int)register0x00000020 + -0x18);
          iVar19 = *(int *)((int)register0x00000020 + -0x20);
          iVar20 = *(int *)((int)register0x00000020 + -0x28);
          iVar21 = *(int *)((int)register0x00000020 + -0x30);
          iVar22 = *(int *)((int)register0x00000020 + -0x38);
        }
        if (uVar8 <= uVar17) break;
        pvVar6 = *(void **)((int)register0x00000020 + -0x10);
        *(undefined1 *)((int)pvVar6 + uVar17) = *(undefined1 *)(iVar14 + 0xc0);
        *(undefined8 *)(iVar18 + uVar17 * 8) = *(undefined8 *)(iVar14 + 0x110);
        piVar3 = *(int **)(iVar14 + 0x48);
        *(int *)(iVar19 + uVar17 * 8) = piVar3[0x34];
        *(undefined8 *)(iVar20 + uVar17 * 8) = *(undefined8 *)(iVar14 + 0x2b8);
        *(undefined8 *)(iVar21 + uVar17 * 8) = *(undefined8 *)(iVar14 + 0x1e8);
        *(int *)(iVar22 + uVar17 * 8) = piVar3[0x31];
        if ((undefined8 *)*piVar3 == (undefined8 *)0x0) {
          uVar10 = 0;
        }
        else {
          uVar10 = *(undefined8 *)*piVar3;
        }
        *(undefined8 *)(iVar11 + uVar17 * 8) = uVar10;
        iVar9 = *(int *)(iVar14 + 0x168);
        *(int *)((int)register0x00000020 + -0x98) =
             *(int *)((int)register0x00000020 + -0x98) + *(int *)(iVar14 + 0x180);
        *(int *)((int)register0x00000020 + -0xa8) =
             *(int *)((int)register0x00000020 + -0xa8) + *(int *)(iVar14 + 0x188);
        iVar16 = iVar16 + *(int *)(iVar14 + 0x178);
        *(int *)((int)register0x00000020 + -0xa0) = iVar16;
        if (iVar9 != 0) {
          uVar10 = *(undefined8 *)(iVar14 + 0x170);
          pcVar4 = *(code **)(iVar9 + 0x18);
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d58e5;
          pvVar6 = (void *)(*pcVar4)(uVar10);
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d58ea;
          runtime_convTstring(*(string *)((int)register0x00000020 + -0xd0),pvVar6);
          *(undefined8 *)((int)register0x00000020 + -0x48) = extraout_RAX_12;
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d590f;
          runtime_mapassign_faststr
                    ((internal_abi_MapType *)&DAT_00a6b450,
                     *(internal_runtime_maps_Map **)((int)register0x00000020 + -0x70),
                     *(string *)((int)register0x00000020 + -0xd0),
                     "collector_errorwritten_packetsflow_lane_dropsflow_queue_peak: cannot parse ,M3.2.0,M11.1.0missing addressunknown networkPartial ContentRequest TimeoutLength RequiredNot ImplementedGateway Timeoutunexpected typebad trailer keyAccept-Encodingnegative offsetnot a directorycopy_file_range/proc/self/mapsno such processadvertise errornetwork is downno medium foundkey has expiredbad system callcomputeMaxProcsupdateMaxProcsGallocmRInternalGC (fractional)write heap dumpasyncpreemptoffcheckfinalizerstracebacklabelsforce gc (idle)sync.Mutex.Lockruntime.Goschedmalloc deadlockruntime error: scan missed a gmisaligned maskruntime: min = runtime: inUse=runtime: max = requested skip=bad panic stackrecovery failedmorestack on g0stopm holding pstartm: m has ppreempt SPWRITEmissing mcache?ms: gomaxprocs=randinit missed]\n\tmorebuf={pc:: no frame (sp=runtime: frame ts set in timertraceback stuckunexpected kindrecord overflowbad certificatePKCS1WithSHA256PKCS1WithSHA384PKCS1WithSHA512ClientAuthType(extensions typeextensions dataunknown versionclient finishedserver finishedinvalid argSize<invalid Value>476837158203125invalid bitSizeinvalid pointerurlstrictcolonsAccept-LanguageX-Forwarded-For/etc/mime.typesapplication/pdfapplication/zipapplication/oggfont/collectionPRIORITY_UPDATEHalfClosedLocalnegative updatex-forwarded-forhttp2xconnect=1trailers_pseudobad_path_methodnot in a cgroupincomplete linejstmpllitinterptarinsecurepathx509usepolicieszipinsecurepathx509keypairleafinvalid integerkeyEnciphermentunsupported KEM0601021504Z0700escape sequenceJan _2 15:04:05accept-encodingaccept-languageinvalid booleannon-minimal tagunknown Go typeavx512vpopcntdqflow_queue_dropsflow_queue_bytesinvalid endpointinvalid listenercannot open page/proc/self/statm.native-status-*invalid v4 HELLOinvalid v5 HELLObinary.BigEndiantime: bad [0-9]*0123456789abcdefinvalid duration/etc/resolv.confhostLookupOrder=non-IPv4 addressnon-IPv6 addressunknown network no colon on linehttpcookiemaxnumContent-EncodingUnencryptedHTTP2Already ReportedMultiple ChoicesPayment Requir..." /* TRUNCATED STRING LITERAL */
                    );
          *extraout_RAX_13 = &DAT_00a8a718;
          if (runtime_writeBarrier._0_4_ == 0) {
            uVar10 = *(undefined8 *)((int)register0x00000020 + -0x48);
            puVar7 = extraout_RAX_13;
          }
          else {
            uVar5 = extraout_RAX_13[1];
            *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5935;
            runtime_gcWriteBarrier2();
            uVar10 = *(undefined8 *)((int)register0x00000020 + -0x48);
            *extraout_R11_02 = uVar10;
            extraout_R11_02[1] = uVar5;
            puVar7 = extraout_RAX_14;
          }
          puVar7[1] = uVar10;
          uVar8 = *(uint *)((int)register0x00000020 + -0x88);
          pvVar6 = *(void **)((int)register0x00000020 + -0x10);
          iVar11 = *(int *)((int)register0x00000020 + -0x40);
                    /* Unresolved local var: int32 new@[???] */
          iVar14 = *(int *)((int)register0x00000020 + -0x68);
          cVar15 = *(char *)((int)register0x00000020 + -0xa9);
          iVar16 = *(int *)((int)register0x00000020 + -0xa0);
          uVar17 = *(uint *)((int)register0x00000020 + -0x90);
          iVar19 = *(int *)((int)register0x00000020 + -0x20);
          iVar20 = *(int *)((int)register0x00000020 + -0x28);
        }
        LOCK();
        psVar1 = (sdword *)(iVar14 + 0x40);
        sVar2 = *psVar1;
        *psVar1 = *psVar1 + -1;
        UNLOCK();
        if ((sdword)(sVar2 + -1) != 0) {
          *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d59b3;
          internal_sync___Mutex__unlockSlow
                    (*(internal_sync_Mutex **)((int)register0x00000020 + -0x60),sVar2 + -1);
          uVar8 = *(uint *)((int)register0x00000020 + -0x88);
          pvVar6 = *(void **)((int)register0x00000020 + -0x10);
          iVar11 = *(int *)((int)register0x00000020 + -0x40);
          cVar15 = *(char *)((int)register0x00000020 + -0xa9);
          iVar16 = *(int *)((int)register0x00000020 + -0xa0);
          uVar17 = *(uint *)((int)register0x00000020 + -0x90);
          iVar19 = *(int *)((int)register0x00000020 + -0x20);
          iVar20 = *(int *)((int)register0x00000020 + -0x28);
        }
        if (cVar15 == '\0') {
          cVar15 = '\0';
        }
        else {
          cVar15 = *(char *)((int)pvVar6 + uVar17);
        }
        uVar17 = uVar17 + 1;
        iVar9 = *(int *)((int)register0x00000020 + -0x80);
        iVar18 = *(int *)((int)register0x00000020 + -0x18);
        iVar21 = *(int *)((int)register0x00000020 + -0x30);
        iVar22 = *(int *)((int)register0x00000020 + -0x38);
        iVar14 = *(int *)((int)register0x00000020 + -0x50);
      }
      *(undefined8 *)((int)register0x00000020 + -0xd8) = 0x6d5ede;
      runtime_panicBounds();
      p = extraout_RAX_47;
    }
    *(main_PoolRouter **)(puVar12 + 8) = p;
    *(undefined8 *)(puVar12 + -8) = 0x6d5ee9;
    runtime_morestack_noctxt();
    p = *(main_PoolRouter **)(puVar12 + 8);
    register0x00000020 = (BADSPACEBASE *)puVar12;
    unaff_RBP = puVar13;
    in_RDI = extraout_RDI;
  } while( true );
}

