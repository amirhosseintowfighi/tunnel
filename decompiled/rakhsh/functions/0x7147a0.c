// rea decompile_all
// name: pxcloud-next/internal/tunnel::pxcloud-next/internal/tunnel.Config.Validate
// address: 0x7147a0
// body: available
// range: 0x7147a0-0x714ef5 inclusive
// non_contiguous: false
// provider: Ghidra 12.2 (ghidra)
// analysis_profile: 8de6b46d1f2a34184bf517fcde9890fb047072c2755489493353ae0a500eecee
// limitations: The session serves operations only after Ghidra reports default auto-analysis complete; incomplete analysis does not expose partial results.; Ghidra Program checkpoint mode is disabled: closing discards metadata edits; original executable bytes are unchanged. For stock ELF/PE/Mach-O on Linux/macOS, set REA_GHIDRA_CHECKPOINT_DIR to a private absolute directory before starting REA (restart MCP after changing its startup environment).; Cancelling an active Ghidra read request stops only that request when Ghidra answers it within 2000 ms, as a decompilation does (REA_GHIDRA_CANCEL_GRACE_MS, default). Cancelling an active edit (annotate_native_function, define_native_data_types, set_address_name, set_addresses_names), or a read Ghidra does not answer in time, terminates the ephemeral database and discards session annotations; the selected target remains open and the next provider query imports the original artifact again.; Default-space addresses use lowercase 0x-prefixed hexadecimal; other address spaces use <percent-encoded-space>:0x<hex>.; Known provider defect ghidra-9996 (jump-table-flow-references-omitted): Ghidra 12.2 can omit jump-table flow references and emit incorrect decompiler output for clang -O0 x86-64 switches whose case labels start above zero. Upstream issue https://github.com/NationalSecurityAgency/ghidra/issues/9996 is closed by c93917a622211349998f641de54cfdbe0e0e5bee, milestone 12.2.1, which is not yet released. This limitation is recorded for parsed 12.2 releases whose patch is below 12.2.1, including a zero patch and a suffix, and clears on 12.2.1. REA's verified switch lane compiles with -O2 and does not cover this shape.; Pseudocode is Ghidra decompiler output, not original source and not text-equivalent to Hopper output.; External functions and functions without an analyzable body return null; other decompiler failures remain explicit.
// pseudocode: provider-specific; not original source


/* Golang function info: {@address 00a63a90 "Flags: []"}
   Golang source: pxcloud-next/internal/tunnel/config.go:125
   Golang stacktrace signature: func pxcloud-next/internal/tunnel.Config.Validate() ???
   Golang signature [from_rtti_method]: func (Config) Validate() error
   Golang method in type {@address 00812660 tunnel.Config} */

error pxcloud-next/internal/tunnel::pxcloud_next_internal_tunnel_Config_Validate
                (pxcloud_next_internal_tunnel_Config self)

{
  char *pcVar1;
  pxcloud_next_internal_tunnel_Config self_00;
  undefined8 *puVar2;
  pxcloud_next_internal_tunnel_Config *ppVar3;
  char cVar4;
  bool bVar5;
  errors_errorString *peVar6;
  net_UDPAddr *self_01;
  net_UDPAddr *self_02;
  regexp_Regexp *prVar7;
  int iVar8;
  uint8 *puVar9;
  uint8 *puVar10;
  undefined8 *puVar11;
  int iVar12;
  unsafe_Pointer extraout_RCX;
  unsafe_Pointer extraout_RCX_00;
  pxcloud_next_internal_tunnel_Config *ppVar13;
  unsafe_Pointer extraout_RCX_01;
  uint uVar14;
  int extraout_RCX_02;
  sdword sVar15;
  error_itab *extraout_RBX;
  error_itab *extraout_RBX_00;
  error_itab *extraout_RBX_01;
  int iVar16;
  byte bVar17;
  int iVar18;
  undefined8 uVar19;
  undefined8 uVar20;
  error eVar21;
  error eVar22;
  error eVar23;
  string sVar24;
  string sVar25;
  error eVar26;
  error eVar27;
  error eVar28;
  error eVar29;
  error eVar30;
  error eVar31;
  error eVar32;
  error eVar33;
  error eVar34;
  error eVar35;
  error eVar36;
  multireturn_net_IP_net_IPNet___error_ mVar37;
  undefined8 auStackY_520 [128];
  undefined8 uVar38;
  undefined8 uVar39;
  undefined1 in_stack_ffffffffffffff00 [200];
  undefined1 auStack_36 [46];
  
  uVar19 = 0;
  uVar20 = 0;
  while (auStack_36 + -0x6a <= CURRENT_G.stackguard0) {
    runtime::runtime_morestack_noctxt();
  }
  if ((self.Role.len != 6) ||
     (((*(sdword *)self.Role.str != 0x65696c63 || (*(short *)(self.Role.str + 4) != 0x746e)) &&
      ((*(sdword *)self.Role.str != 0x76726573 || (*(short *)(self.Role.str + 4) != 0x7265)))))) {
    peVar6 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar6->s).len = 0xc;
    (peVar6->s).str = &DAT_008218b0;
    eVar21.data = peVar6;
    eVar21.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
    return eVar21;
  }
  if ((((self.Carrier.len != 3) || (*(short *)self.Carrier.str != 0x6475)) ||
      (self.Carrier.str[2] != 'p')) &&
     (((self.Carrier.len != 6 || (*(sdword *)self.Carrier.str != 0x74776172)) ||
      (*(short *)(self.Carrier.str + 4) != 0x7063)))) {
    peVar6 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar6->s).len = 0xf;
    (peVar6->s).str = &DAT_00822abf;
    eVar22.data = peVar6;
    eVar22.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
    return eVar22;
  }
  if (((self.Profile.len != 8) || (*(int *)self.Profile.str != 0x647261646e617473)) &&
     ((self.Profile.len != 6 ||
      ((*(sdword *)self.Profile.str != 0x696d6167 || (*(short *)(self.Profile.str + 4) != 0x676e))))
     )) {
    peVar6 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar6->s).len = 0xf;
    (peVar6->s).str = &DAT_00822ace;
    eVar23.data = peVar6;
    eVar23.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
    return eVar23;
  }
  pxcloud_next_internal_tunnel_Endpoint(self.Listen.str,self.Listen.len);
  if (extraout_RBX != (error_itab *)0x0) {
    eVar29.data = extraout_RCX;
    eVar29.tab = extraout_RBX;
    return eVar29;
  }
  pxcloud_next_internal_tunnel_Endpoint(self.Peer.str,self.Peer.len);
  if (extraout_RBX_00 != (error_itab *)0x0) {
    eVar28.data = extraout_RCX_00;
    eVar28.tab = extraout_RBX_00;
    return eVar28;
  }
  sVar24 = net::net___UDPAddr__String(self_01);
  sVar25 = net::net___UDPAddr__String(self_02);
  if ((sVar24.len == sVar25.len) &&
     (cVar4 = runtime::runtime_memequal(sVar24.str,sVar25.str), cVar4 != '\0')) {
    peVar6 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar6->s).len = 0x21;
    (peVar6->s).str =
         "local and peer endpoints coincidetoo many levels of symbolic linksreflect: slice index out of rangesync: RUnlock of unlocked RWMutex of method on nil interface valuereflect: Field index out of rangereflect: array index out of rangereflect.Value.Equal: invalid Kindslice bounds out of range [%x:%y]SIGCHLD: child status has changedSIGTTIN: background read from ttySIGXFSZ: file size limit exceededbase outside usable address spaceruntime: memory allocated by OS [misrounded allocation in sysAlloc/cpu/classes/gc/pause:cpu-seconds/cpu/classes/gc/total:cpu-seconds/gc/limiter/last-enabled:gc-cycle/memory/classes/heap/stacks:bytes/memory/classes/heap/unused:bytes/sched/pauses/stopping/gc:seconds/sched/pauses/total/other:secondsmin must be a non-zero power of 2runtime: failed mSpanList.insert runtime: epollcreate failed with runtime: morestack on g0, stack [runtime: castogscanstatus oldval=stoplockedm: inconsistent lockingfindRunnable: negative nmspinningfreeing stack not in a stack spanstackalloc not on scheduler stackruntime: goroutine stack exceeds runtime: text offset out of rangetimer period must be non-negativetoo many concurrent timer firingsruntime: name offset out of rangeruntime: type offset out of rangeskip everything and stop the walkwaiting for unsupported file type142108547152020037174224853515625710542735760100185871124267578125fixedFtoa called with digits > 18go package net: confVal.netCgo = ecdsa: invalid private key lengthtls: unknown public key algorithmx509: invalid RSA public exponentx509: SAN rfc822Name is malformedx509: invalid extended key usagesdigitalSignaturecontentCommitmentfailed to access pool read buffer[handshake] try to resume session[handshake] get saved session: %xconcurrent map read and map writetable must have positive capacityGODEBUG: no value specified for \"crypto: requested hash function #ed25519: bad private key length: SigEd25519 no Ed25519 collisions\x01SigEd25519 no Ed25519 collisions"
    ;
    eVar27.data = peVar6;
    eVar27.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
    return eVar27;
  }
  sVar24.len = 0x1d;
  sVar24.str = "^[a-zA-Z][a-zA-Z0-9_-]{0,14}$";
  prVar7 = regexp::regexp_MustCompile(sVar24);
  iVar8 = regexp::regexp___Regexp__doExecute(prVar7);
  if (iVar8 == 0) {
    peVar6 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
    (peVar6->s).len = 0x10;
    (peVar6->s).str = &DAT_00823094;
    eVar26.data = peVar6;
    eVar26.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
    return eVar26;
  }
  mVar37 = net::net_ParseCIDR(self.Address);
  iVar8 = mVar37.~r0.len;
  puVar9 = mVar37.~r0.array;
  if (mVar37.~r2.tab != (error_itab *)0x0) goto LAB_00714ab9;
  if (iVar8 == 4) {
    puVar10 = puVar9;
  }
  else {
    if (iVar8 == 0x10) {
      for (iVar12 = 0; iVar12 < 10; iVar12 = iVar12 + 1) {
        if (puVar9[iVar12] != 0) goto LAB_00714eb1;
      }
      if ((puVar9[10] == 0xff) && (puVar9[0xb] == 0xff)) {
        puVar10 = puVar9 + 0xc;
        goto LAB_00714aea;
      }
    }
LAB_00714eb1:
    puVar10 = (uint8 *)0x0;
  }
LAB_00714aea:
  if (puVar10 != (uint8 *)0x0) {
    bVar5 = net::net_IP_IsPrivate(mVar37.~r0);
    if (bVar5) {
      puVar10 = ((mVar37.~r1)->Mask).array;
      iVar12 = ((mVar37.~r1)->Mask).len;
      iVar16 = 0;
      for (iVar18 = 0; iVar18 < iVar12; iVar18 = iVar18 + 1) {
        bVar17 = puVar10[iVar18];
        if (bVar17 != 0xff) goto LAB_00714e6a;
        iVar16 = iVar16 + 8;
      }
LAB_00714b45:
      if (iVar16 == -1) {
        iVar16 = 0;
      }
      if (iVar16 != 0x1e) {
        peVar6 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
        (peVar6->s).len = 0x17;
        (peVar6->s).str = &DAT_00826040;
        eVar31.data = peVar6;
        eVar31.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
        return eVar31;
      }
      puVar10 = puVar9;
      if (iVar8 != 4) {
        if (iVar8 != 0x10) goto LAB_00714bba;
        iVar12 = 0;
        goto LAB_00714e28;
      }
      uVar14 = 4;
LAB_00714bc0:
      if (uVar14 < 4) {
        iVar12 = runtime::runtime_panicBounds();
        iVar8 = extraout_RCX_02;
        do {
          iVar12 = iVar12 + 1;
LAB_00714e28:
          if (9 < iVar12) {
            if ((puVar10[10] == 0xff) && (puVar10[0xb] == 0xff)) {
              puVar10 = puVar10 + 0xc;
              uVar14 = 4;
              goto LAB_00714bc0;
            }
            break;
          }
        } while (puVar10[iVar12] == 0);
LAB_00714bba:
        uVar14 = 0;
        puVar10 = (uint8 *)0x0;
        goto LAB_00714bc0;
      }
      if ((puVar10[3] & 3) != 0) {
        if (iVar8 == 4) {
          uVar14 = 4;
          goto LAB_00714c35;
        }
        if (iVar8 == 0x10) {
          for (iVar8 = 0; iVar8 < 10; iVar8 = iVar8 + 1) {
            if (puVar9[iVar8] != 0) goto LAB_00714de5;
          }
          if ((puVar9[10] == 0xff) && (puVar9[0xb] == 0xff)) {
            puVar9 = puVar9 + 0xc;
            uVar14 = 4;
            goto LAB_00714c35;
          }
        }
LAB_00714de5:
        while( true ) {
          uVar14 = 0;
          puVar9 = (uint8 *)0x0;
LAB_00714c35:
          if (3 < uVar14) break;
          runtime::runtime_panicBounds();
        }
        if ((puVar9[3] & 3) != 3) {
          if (0x20c < self.MTU - 0x240U) {
            peVar6 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
            (peVar6->s).len = 0x19;
            (peVar6->s).str = &DAT_00826f6c;
            eVar36.data = peVar6;
            eVar36.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
            return eVar36;
          }
          if (999 < self.RateMbps - 1U) {
            peVar6 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
            (peVar6->s).len = 0x19;
            (peVar6->s).str = &DAT_00826f85;
            eVar35.data = peVar6;
            eVar35.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
            return eVar35;
          }
          sVar25.len = 0x16;
          sVar25.str = "^PXCloud:[a-f0-9]{32}$";
          prVar7 = regexp::regexp_MustCompile(sVar25);
          uVar38 = uVar19;
          uVar39 = uVar20;
          iVar8 = regexp::regexp___Regexp__doExecute(prVar7);
          if (iVar8 == 0) {
            peVar6 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
            (peVar6->s).len = 0xd;
            (peVar6->s).str = &DAT_00821f99;
            eVar34.data = peVar6;
            eVar34.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
            return eVar34;
          }
          sVar15 = 3;
          puVar2 = auStackY_520 + 0x80;
          ppVar3 = &self;
          do {
            ppVar13 = ppVar3;
            puVar11 = puVar2;
            iVar8 = (ppVar13->Role).len;
            *puVar11 = (ppVar13->Role).str;
            puVar11[1] = iVar8;
            iVar8 = (ppVar13->Listen).len;
            puVar11[2] = (ppVar13->Listen).str;
            puVar11[3] = iVar8;
            iVar8 = (ppVar13->Peer).len;
            puVar11[4] = (ppVar13->Peer).str;
            puVar11[5] = iVar8;
            iVar8 = (ppVar13->Carrier).len;
            puVar11[6] = (ppVar13->Carrier).str;
            puVar11[7] = iVar8;
            sVar15 = sVar15 + -1;
            puVar2 = puVar11 + 8;
            ppVar3 = (pxcloud_next_internal_tunnel_Config *)&ppVar13->Profile;
          } while (sVar15 != 0);
          iVar8 = (ppVar13->Profile).len;
          puVar11[8] = (ppVar13->Profile).str;
          puVar11[9] = iVar8;
          iVar8 = (ppVar13->Tun).len;
          puVar11[10] = (ppVar13->Tun).str;
          puVar11[0xb] = iVar8;
          pcVar1 = (ppVar13->Address).str;
          puVar11[0xb] = (ppVar13->Tun).len;
          puVar11[0xc] = pcVar1;
          self_00.Role.len = uVar20;
          self_00.Role.str = (char *)uVar19;
          self_00.Listen.str = (char *)uVar38;
          self_00.Listen.len = uVar39;
          self_00.Peer.str = (char *)in_stack_ffffffffffffff00._0_8_;
          self_00.Peer.len = in_stack_ffffffffffffff00._8_8_;
          self_00.Carrier.str = (char *)in_stack_ffffffffffffff00._16_8_;
          self_00.Carrier.len = in_stack_ffffffffffffff00._24_8_;
          self_00.Profile.str = (char *)in_stack_ffffffffffffff00._32_8_;
          self_00.Profile.len = in_stack_ffffffffffffff00._40_8_;
          self_00.Tun.str = (char *)in_stack_ffffffffffffff00._48_8_;
          self_00.Tun.len = in_stack_ffffffffffffff00._56_8_;
          self_00.Address.str = (char *)in_stack_ffffffffffffff00._64_8_;
          self_00.Address.len = in_stack_ffffffffffffff00._72_8_;
          self_00.MTU = in_stack_ffffffffffffff00._80_8_;
          self_00.Certificate.str = (char *)in_stack_ffffffffffffff00._88_8_;
          self_00.Certificate.len = in_stack_ffffffffffffff00._96_8_;
          self_00.PrivateKey.str = (char *)in_stack_ffffffffffffff00._104_8_;
          self_00.PrivateKey.len = in_stack_ffffffffffffff00._112_8_;
          self_00.PeerCertificate.str = (char *)in_stack_ffffffffffffff00._120_8_;
          self_00.PeerCertificate.len = in_stack_ffffffffffffff00._128_8_;
          self_00.PeerSHA256.str = (char *)in_stack_ffffffffffffff00._136_8_;
          self_00.PeerSHA256.len = in_stack_ffffffffffffff00._144_8_;
          self_00.RateMbps = in_stack_ffffffffffffff00._152_8_;
          self_00.TCPDatagrams = (bool)in_stack_ffffffffffffff00[0xa0];
          self_00._193_7_ = in_stack_ffffffffffffff00._161_7_;
          self_00.StatusPath.str = (char *)in_stack_ffffffffffffff00._168_8_;
          self_00.StatusPath.len = in_stack_ffffffffffffff00._176_8_;
          self_00.Owner.str = (char *)in_stack_ffffffffffffff00._184_8_;
          self_00.Owner.len = in_stack_ffffffffffffff00._192_8_;
          pxcloud_next_internal_tunnel_Config_DTLSConfig(self_00);
          eVar33.data = extraout_RCX_01;
          eVar33.tab = extraout_RBX_01;
          return eVar33;
        }
      }
      peVar6 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
      (peVar6->s).len = 0x25;
      (peVar6->s).str = &DAT_0082cebc;
      eVar32.data = peVar6;
      eVar32.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
      return eVar32;
    }
  }
LAB_00714ab9:
  peVar6 = runtime::runtime_newobject(&errors::errors_errorString___Struct_type.Type);
  (peVar6->s).len = 0x1e;
  (peVar6->s).str = &DAT_008294c9;
  eVar30.data = peVar6;
  eVar30.tab = (error_itab *)&errors::_errors_errorString__implements__error__itab;
  return eVar30;
LAB_00714e6a:
  for (; (bVar17 & 0x80) != 0; bVar17 = bVar17 * '\x02') {
    iVar16 = iVar16 + 1;
  }
  if (bVar17 == 0) {
    do {
      iVar18 = iVar18 + 1;
      if (iVar12 <= iVar18) goto LAB_00714b45;
    } while (puVar10[iVar18] == 0);
    iVar16 = -1;
  }
  else {
    iVar16 = -1;
  }
  goto LAB_00714b45;
}

